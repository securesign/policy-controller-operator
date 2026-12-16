package webhook

import (
	"context"
	"fmt"

	authorizationv1 "k8s.io/api/authorization/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

func checkPrivilegedUser(ctx context.Context, k8sClient client.Client) error {
	req, err := admission.RequestFromContext(ctx)
	if err != nil {
		return fmt.Errorf("unable to retrieve admission request: %w", err)
	}

	extra := make(map[string]authorizationv1.ExtraValue, len(req.UserInfo.Extra))
	for k, v := range req.UserInfo.Extra {
		extra[k] = authorizationv1.ExtraValue(v)
	}

	sar := &authorizationv1.SubjectAccessReview{
		Spec: authorizationv1.SubjectAccessReviewSpec{
			User:   req.UserInfo.Username,
			UID:    req.UserInfo.UID,
			Groups: req.UserInfo.Groups,
			Extra:  extra,
			ResourceAttributes: &authorizationv1.ResourceAttributes{
				Verb:     "create",
				Group:    "rbac.authorization.k8s.io",
				Resource: "clusterroles",
			},
		},
	}
	if err := k8sClient.Create(ctx, sar); err != nil {
		return fmt.Errorf("authorization check failed: %w", err)
	}
	if !sar.Status.Allowed {
		return fmt.Errorf("user %q does not have sufficient cluster privileges to manage this resource", req.UserInfo.Username)
	}
	return nil
}
