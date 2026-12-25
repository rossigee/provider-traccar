package controller

import (
	"context"

	"github.com/crossplane/crossplane-runtime/pkg/controller"
	"github.com/crossplane/crossplane-runtime/pkg/ratelimiter"
	"github.com/crossplane/crossplane-runtime/pkg/resource"
	"github.com/crossplane/crossplane-runtime/pkg/reconciler/managed"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"github.com/rossigee/crossplane-providers/provider-traccar/pkg/resource"
)

const controllerName = "provider-traccar"

func Setup(mgr manager.Manager, opts controller.Options) error {
	ratelimiter.WithRateLimiter(controller.DefaultRateLimiter)(mgr, controllerName)

	c, err := managed.NewReconciler(
		mgr,
		resource.NewProviderConfig(mgr.GetClient()),
		managed.WithExternalConnecter(&connector{kube: mgr.GetClient()}),
		managed.WithInitializers(managed.WithName()),
		managed.WithLogger(managed.WithLogger(mgr.GetLogger().WithValues("controller", controllerName))),
		managed.WithRecorder(managed.WithRecorder(mgr.GetEventRecorderFor(controllerName))),
	)
	if err != nil {
		return err
	}

	return c.SetupWithManager(mgr, opts)
}

type connector struct {
	kube resource.Client
}

func (c *connector) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	return &external{client: c.kube}, nil
}

type external struct {
	client resource.Client
}

func (e *external) Observe(ctx context.Context, mg resource.Managed) (managed.ExternalObservation, error) {
	return managed.ExternalObservation{}, nil
}

func (e *external) Connect(ctx context.Context, mg resource.Managed) (managed.ExternalClient, error) {
	return &external{client: e.client}, nil
}

func (e *external) Disconnect(ctx context.Context, mg resource.Managed) error {
	return nil
}

func (e *external) Create(ctx context.Context, mg resource.Managed) (managed.ExternalCreation, error) {
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, mg resource.Managed) (managed.ExternalUpdate, error) {
	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, mg resource.Managed) error {
	return nil
}
