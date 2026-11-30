// Package plugin implements the command to start the CNPG-I plugin server.
package plugin

import (
	"fmt"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	"github.com/cloudnative-pg/cnpg-i-machinery/pkg/pluginhelper/http"
	"github.com/cloudnative-pg/cnpg-i/pkg/lifecycle"
	cnpgiReconciler "github.com/cloudnative-pg/cnpg-i/pkg/reconciler"
	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/cnpg-i-zeropod/cnpg-i-zeropod/internal/identity"
	lifecycleImpl "github.com/cnpg-i-zeropod/cnpg-i-zeropod/internal/lifecycle"
	"github.com/cnpg-i-zeropod/cnpg-i-zeropod/internal/reconcilerhooks"
)

// NewCmd creates the `plugin` subcommand that starts the gRPC server.
func NewCmd() *cobra.Command {
	cmd := http.CreateMainCmd(identity.Implementation{}, func(server *grpc.Server) error {
		lifecycle.RegisterOperatorLifecycleServer(server, lifecycleImpl.Implementation{})

		k8sClient, err := newClient()
		if err != nil {
			return err
		}
		cnpgiReconciler.RegisterReconcilerHooksServer(
			server,
			reconcilerhooks.New(reconcilerhooks.Deps{Client: k8sClient}),
		)
		return nil
	})

	cmd.Use = "plugin"
	cmd.Short = "Start the CNPG-I zeropod plugin server"

	return cmd
}

func newClient() (client.Client, error) {
	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		return nil, fmt.Errorf("adding client-go scheme: %w", err)
	}
	if err := cnpgv1.AddToScheme(scheme); err != nil {
		return nil, fmt.Errorf("adding CNPG scheme: %w", err)
	}

	k8sClient, err := client.New(ctrl.GetConfigOrDie(), client.Options{Scheme: scheme})
	if err != nil {
		return nil, fmt.Errorf("creating kubernetes client: %w", err)
	}
	return k8sClient, nil
}
