#!/bin/bash
set -euo pipefail

IMAGES_ENV="${1:-config/manager/images.env}"
VALUES_FILE="${2:-helm-charts/policy-controller-operator/values.yaml}"

PC_LINE=$(grep '^RELATED_IMAGE_POLICY_CONTROLLER=' "$IMAGES_ENV" || true)
CLI_LINE=$(grep '^RELATED_IMAGE_OSE_CLI=' "$IMAGES_ENV" || true)

if [ -z "$PC_LINE" ] || [ -z "$CLI_LINE" ]; then
  echo "ERROR: could not extract image references from $IMAGES_ENV" >&2
  exit 1
fi

PC_REPO=$(echo "$PC_LINE" | sed 's/^[^=]*=//; s/@sha256:.*//')
PC_DIGEST=$(echo "$PC_LINE" | sed 's/.*@sha256://')

CLI_REPO=$(echo "$CLI_LINE" | sed 's/^[^=]*=//; s/@sha256:.*//')
CLI_DIGEST=$(echo "$CLI_LINE" | sed 's/.*@sha256://')

if [ -z "$PC_REPO" ] || [ -z "$PC_DIGEST" ] || [ -z "$CLI_REPO" ] || [ -z "$CLI_DIGEST" ]; then
  echo "ERROR: could not parse image references from $IMAGES_ENV" >&2
  exit 1
fi

# Validate digests are 64-character hex strings
for digest_name in PC_DIGEST CLI_DIGEST; do
  digest_val="${!digest_name}"
  if ! echo "$digest_val" | grep -qE '^[a-f0-9]{64}$'; then
    echo "ERROR: ${digest_name} is not a valid sha256 digest: ${digest_val}" >&2
    exit 1
  fi
done

# Update webhook image (between "webhook:" and "leasescleanup:" sections)
sed -i '/^[[:space:]]*webhook:/,/^[[:space:]]*leasescleanup:/ {
  /^[[:space:]]*repository:/ s|repository: .*|repository: '"${PC_REPO}"'|
  /^[[:space:]]*version:/ s|version: .*|version: sha256:'"${PC_DIGEST}"'|
}' "$VALUES_FILE"

# Update leasescleanup image (after "leasescleanup:" section)
sed -i '/^[[:space:]]*leasescleanup:/,/^[[:space:]]*commonNodeSelector:/ {
  /^[[:space:]]*repository:/ s|repository: .*|repository: '"${CLI_REPO}"'@sha256|
  /^[[:space:]]*version:/ s|version: .*|version: '"${CLI_DIGEST}"'|
}' "$VALUES_FILE"

if ! grep -q "repository: ${PC_REPO}$" "$VALUES_FILE"; then
  echo "ERROR: failed to update policy-controller repository in $VALUES_FILE" >&2
  exit 1
fi
if ! grep -q "version: sha256:${PC_DIGEST}" "$VALUES_FILE"; then
  echo "ERROR: failed to update policy-controller digest in $VALUES_FILE" >&2
  exit 1
fi
if ! grep -q "repository: ${CLI_REPO}@sha256$" "$VALUES_FILE"; then
  echo "ERROR: failed to update ose-cli repository in $VALUES_FILE" >&2
  exit 1
fi
if ! grep -q "version: ${CLI_DIGEST}" "$VALUES_FILE"; then
  echo "ERROR: failed to update ose-cli digest in $VALUES_FILE" >&2
  exit 1
fi

echo "Synced images from $IMAGES_ENV to $VALUES_FILE"
echo "  POLICY_CONTROLLER: ${PC_REPO}@sha256:${PC_DIGEST}"
echo "  OSE_CLI: ${CLI_REPO}@sha256:${CLI_DIGEST}"
