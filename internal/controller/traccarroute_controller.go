package controller

import (
	"context"
	"fmt"

	providertraccarv1alpha1 "github.com/crossplane-contrib/provider-traccar/apis/v1alpha1"
	"github.com/crossplane-contrib/provider-traccar/internal/clients"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/controller-runtime/pkg/source"
)

// TraccarRouteController reconciles a TraccarRoute object.
type TraccarRouteController struct {
	client   client.Client
	scheme   *runtime.Scheme
	recorder record.EventRecorder
}

// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccarroutes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccarroutes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccarroutes/finalizers,verbs=update

// Reconcile reconciles a TraccarRoute object.
func (r *TraccarRouteController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := ctrl.LoggerFrom(ctx)

	// Fetch the TraccarRoute instance
	// ...

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *TraccarRouteController) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&providertraccarv1alpha1.TraccarRoute{}).
		Complete(r)
}
