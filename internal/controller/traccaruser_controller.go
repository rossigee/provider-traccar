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

// TraccarUserController reconciles a TraccarUser object.
type TraccarUserController struct {
	client   client.Client
	scheme   *runtime.Scheme
	recorder record.EventRecorder
}

// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccarusers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccarusers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccarusers/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccarusers/finalizers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefstatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefstatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefclaims,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefclaimstatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefclaimstatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefusages,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefusagestatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefusagestatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptions,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptionstatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptionstatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptions/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefclaims/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefusages/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptions/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefstatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefstatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefclaims,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefclaimstatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefclaimstatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefusages,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefusagestatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefusagestatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptions,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptionstatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptionstatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptions/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefstatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefstatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefclaims,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefclaimstatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefclaimstatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefusages,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefusagestatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefusagestatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptions,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptionstatus,verbs=get;update;patch
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptionstatus/finalizers,verbs=update
// +kubebuilder:rbac:groups=provider-traccar.crossplane.io,resources=traccaruserrefsubscriptions/finalizers,verbs=update

// Reconcile reconciles a TraccarUser object.
func (r *TraccarUserController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := ctrl.LoggerFrom(ctx)

	// Fetch the TraccarUser instance
	// ...

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *TraccarUserController) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&providertraccarv1alpha1.TraccarUser{}).
		Owns(&providertraccarv1alpha1.TraccarUserRef{}).
		Owns(&providertraccarv1alpha1.TraccarUserRefStatus{}).
		Owns(&providertraccarv1alpha1.TraccarUserRefClaim{}).
		Owns(&providertraccarv1alpha1.TraccarUserRefClaimStatus{}).
		Owns(&providertraccarv1alpha1.TraccarUserRefUsage{}).
		Owns(&providertraccarv1alpha1.TraccarUserRefUsageStatus{}).
		Owns(&providertraccarv1alpha1.TraccarUserRefSubscription{}).
		Owns(&providertraccarv1alpha1.TraccarUserRefSubscriptionStatus{}).
		Complete(r)
}
