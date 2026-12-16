package webhook

import (
	"context"
	"fmt"

	"github.com/securesign/policy-controller-operator/cmd/internal/constants"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// +kubebuilder:webhook:path=/validate,mutating=false,failurePolicy=fail,groups=rhtas.charts.redhat.com,resources=policycontrollers,verbs=create;update;delete,versions=v1alpha1,name=policycontrollers.rhtas.charts.redhat.com
// PolicyControllerValidator validates PolicyControllerResources
type PolicyControllerValidator struct {
	Client client.Client
}

// validate validates PolicyControllerResources namespace and user privileges
func (v *PolicyControllerValidator) validate(ctx context.Context, obj *unstructured.Unstructured) (admission.Warnings, error) {
	log := logf.FromContext(ctx)

	if ns := obj.GetNamespace(); ns != constants.PolicyControllerInstallNs {
		err := fmt.Errorf("%s objects may only be managed in the %q namespace (got %q)", obj.GetKind(), constants.PolicyControllerInstallNs, ns)
		log.Info("denying request: wrong namespace", "namespace", ns)
		return nil, err
	}

	if err := checkPrivilegedUser(ctx, v.Client); err != nil {
		log.Info("denying request: insufficient privileges", "error", err)
		return nil, err
	}

	return nil, nil
}

func (v *PolicyControllerValidator) ValidateCreate(ctx context.Context, obj *unstructured.Unstructured) (admission.Warnings, error) {
	return v.validate(ctx, obj)
}

func (v *PolicyControllerValidator) ValidateUpdate(ctx context.Context, oldObj, newObj *unstructured.Unstructured) (admission.Warnings, error) {
	return v.validate(ctx, newObj)
}

// ValidateDelete skips namespace validation so admins can clean up resources created before the webhook existed.
func (v *PolicyControllerValidator) ValidateDelete(ctx context.Context, obj *unstructured.Unstructured) (admission.Warnings, error) {
	log := logf.FromContext(ctx)

	if err := checkPrivilegedUser(ctx, v.Client); err != nil {
		log.Info("denying delete: insufficient privileges", "error", err)
		return nil, err
	}
	return nil, nil
}
