package webhook_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/securesign/policy-controller-operator/cmd/internal/constants"
	"github.com/securesign/policy-controller-operator/cmd/internal/webhook"
	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

func newFakeClient(allowed bool) client.Client {
	scheme := runtime.NewScheme()
	_ = authorizationv1.AddToScheme(scheme)

	return fake.NewClientBuilder().
		WithScheme(scheme).
		WithInterceptorFuncs(interceptor.Funcs{
			Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
				if sar, ok := obj.(*authorizationv1.SubjectAccessReview); ok {
					sar.Status.Allowed = allowed
					return nil
				}
				return c.Create(ctx, obj, opts...)
			},
		}).
		Build()
}

func newFailingClient() client.Client {
	scheme := runtime.NewScheme()
	_ = authorizationv1.AddToScheme(scheme)

	return fake.NewClientBuilder().
		WithScheme(scheme).
		WithInterceptorFuncs(interceptor.Funcs{
			Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
				if _, ok := obj.(*authorizationv1.SubjectAccessReview); ok {
					return fmt.Errorf("API server unavailable")
				}
				return c.Create(ctx, obj, opts...)
			},
		}).
		Build()
}

func privilegedContext() context.Context {
	req := admission.Request{
		AdmissionRequest: admissionv1.AdmissionRequest{
			UserInfo: authenticationv1.UserInfo{
				Username: "cluster-admin",
				Groups:   []string{"system:masters"},
			},
		},
	}
	return admission.NewContextWithRequest(context.Background(), req)
}

func unprivilegedContext() context.Context {
	req := admission.Request{
		AdmissionRequest: admissionv1.AdmissionRequest{
			UserInfo: authenticationv1.UserInfo{
				Username: "tenant-user",
				Groups:   []string{"system:authenticated"},
			},
		},
	}
	return admission.NewContextWithRequest(context.Background(), req)
}

func TestPolicyControllerValidator(t *testing.T) {
	tests := []struct {
		name      string
		obj       *unstructured.Unstructured
		ctx       context.Context
		allowed   bool
		expectErr bool
	}{
		{
			name:      "correct namespace and privileged user",
			obj:       GeneratePolicyControllerObj(constants.PolicyControllerInstallNs),
			ctx:       privilegedContext(),
			allowed:   true,
			expectErr: false,
		},
		{
			name:      "correct namespace but unprivileged user",
			obj:       GeneratePolicyControllerObj(constants.PolicyControllerInstallNs),
			ctx:       unprivilegedContext(),
			allowed:   false,
			expectErr: true,
		},
		{
			name:      "wrong namespace",
			obj:       GeneratePolicyControllerObj("default"),
			ctx:       privilegedContext(),
			allowed:   true,
			expectErr: true,
		},
		{
			name:      "empty object with no namespace",
			obj:       &unstructured.Unstructured{},
			ctx:       privilegedContext(),
			allowed:   true,
			expectErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			validator := webhook.PolicyControllerValidator{Client: newFakeClient(tc.allowed)}

			_, createErr := validator.ValidateCreate(tc.ctx, tc.obj)
			if tc.expectErr {
				require.Error(t, createErr)
			} else {
				require.NoError(t, createErr)
			}

			_, updateErr := validator.ValidateUpdate(tc.ctx, tc.obj, tc.obj)
			if tc.expectErr {
				require.Error(t, updateErr)
			} else {
				require.NoError(t, updateErr)
			}
		})
	}
}

func TestPolicyControllerValidatorDelete(t *testing.T) {
	tests := []struct {
		name      string
		obj       *unstructured.Unstructured
		ctx       context.Context
		allowed   bool
		expectErr bool
	}{
		{
			name:      "privileged user can delete",
			obj:       GeneratePolicyControllerObj(constants.PolicyControllerInstallNs),
			ctx:       privilegedContext(),
			allowed:   true,
			expectErr: false,
		},
		{
			name:      "unprivileged user denied delete",
			obj:       GeneratePolicyControllerObj(constants.PolicyControllerInstallNs),
			ctx:       unprivilegedContext(),
			allowed:   false,
			expectErr: true,
		},
		{
			name:      "privileged user can delete from wrong namespace",
			obj:       GeneratePolicyControllerObj("default"),
			ctx:       privilegedContext(),
			allowed:   true,
			expectErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			validator := webhook.PolicyControllerValidator{Client: newFakeClient(tc.allowed)}

			_, err := validator.ValidateDelete(tc.ctx, tc.obj)
			if tc.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestPolicyControllerValidatorSARFailure(t *testing.T) {
	validator := webhook.PolicyControllerValidator{Client: newFailingClient()}
	obj := GeneratePolicyControllerObj(constants.PolicyControllerInstallNs)

	_, err := validator.ValidateCreate(privilegedContext(), obj)
	require.Error(t, err, "should deny when SAR API is unavailable")
	require.Contains(t, err.Error(), "authorization check failed")

	_, err = validator.ValidateUpdate(privilegedContext(), obj, obj)
	require.Error(t, err, "should deny when SAR API is unavailable")

	_, err = validator.ValidateDelete(privilegedContext(), obj)
	require.Error(t, err, "should deny when SAR API is unavailable")
}
