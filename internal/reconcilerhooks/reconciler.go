// Package reconcilerhooks implements the CNPG-I reconciler hooks used to skip
// CNPG reconciliation while every instance of a cluster is scaled down.
package reconcilerhooks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	cnpgiReconciler "github.com/cloudnative-pg/cnpg-i/pkg/reconciler"
	"github.com/cloudnative-pg/machinery/pkg/log"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/cnpg-i-zeropod/cnpg-i-zeropod/internal/zeropod"
)

const (
	defaultRequeueAfterSeconds = 30
	requeueAfterEnv            = "ZEROPOD_REQUEUE_AFTER_SECONDS"
)

type Implementation struct {
	cnpgiReconciler.UnimplementedReconcilerHooksServer

	client       client.Client
	requeueAfter int64
}

type Deps struct {
	Client       client.Client
	RequeueAfter int64
}

func New(deps Deps) *Implementation {
	requeueAfter := deps.RequeueAfter
	if requeueAfter <= 0 {
		requeueAfter = requeueAfterFromEnv()
	}
	return &Implementation{
		client:       deps.Client,
		requeueAfter: requeueAfter,
	}
}

func requeueAfterFromEnv() int64 {
	raw := os.Getenv(requeueAfterEnv)
	if raw == "" {
		return defaultRequeueAfterSeconds
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return defaultRequeueAfterSeconds
	}
	return value
}

func (i *Implementation) GetCapabilities(
	context.Context,
	*cnpgiReconciler.ReconcilerHooksCapabilitiesRequest,
) (*cnpgiReconciler.ReconcilerHooksCapabilitiesResult, error) {
	return &cnpgiReconciler.ReconcilerHooksCapabilitiesResult{
		ReconcilerCapabilities: []*cnpgiReconciler.ReconcilerHooksCapability{
			{Kind: cnpgiReconciler.ReconcilerHooksCapability_KIND_CLUSTER},
		},
	}, nil
}

func (i *Implementation) Pre(
	ctx context.Context,
	req *cnpgiReconciler.ReconcilerHooksRequest,
) (*cnpgiReconciler.ReconcilerHooksResult, error) {
	logger := log.FromContext(ctx).WithName("cnpg_i_zeropod_reconciler_hooks")

	cluster := &cnpgv1.Cluster{}
	if err := json.Unmarshal(req.GetClusterDefinition(), cluster); err != nil {
		return nil, fmt.Errorf("unmarshaling cluster definition: %w", err)
	}

	scaledDown, err := i.allInstancesScaledDown(ctx, cluster)
	if err != nil {
		return nil, err
	}
	if !scaledDown {
		return continueResult(), nil
	}

	logger.Debug("skipping reconcile for scaled-down cluster",
		"cluster", cluster.Name,
		"namespace", cluster.Namespace,
		"requeueAfter", i.requeueAfter)

	return &cnpgiReconciler.ReconcilerHooksResult{
		Behavior:     cnpgiReconciler.ReconcilerHooksResult_BEHAVIOR_REQUEUE,
		RequeueAfter: i.requeueAfter,
	}, nil
}

func (i *Implementation) Post(
	context.Context,
	*cnpgiReconciler.ReconcilerHooksRequest,
) (*cnpgiReconciler.ReconcilerHooksResult, error) {
	return continueResult(), nil
}

func continueResult() *cnpgiReconciler.ReconcilerHooksResult {
	return &cnpgiReconciler.ReconcilerHooksResult{
		Behavior: cnpgiReconciler.ReconcilerHooksResult_BEHAVIOR_CONTINUE,
	}
}

func (i *Implementation) allInstancesScaledDown(ctx context.Context, cluster *cnpgv1.Cluster) (bool, error) {
	pods := &corev1.PodList{}
	if err := i.client.List(ctx, pods,
		client.InNamespace(cluster.Namespace),
		client.MatchingLabels{
			zeropod.LabelCluster: cluster.Name,
			zeropod.LabelPodRole: zeropod.PodRoleInstance,
		},
	); err != nil {
		return false, fmt.Errorf("listing instances for cluster %s: %w", cluster.Name, err)
	}

	expected := cluster.Spec.Instances
	if expected <= 0 {
		expected = 1
	}
	if len(pods.Items) < expected {
		return false, nil
	}

	for idx := range pods.Items {
		if !podScaledDown(&pods.Items[idx]) {
			return false, nil
		}
	}
	return true, nil
}

func podScaledDown(pod *corev1.Pod) bool {
	found := false
	for key, value := range pod.Labels {
		if !strings.HasPrefix(key, zeropod.StatusLabelPrefix) {
			continue
		}
		found = true
		if value != zeropod.StatusScaledDown {
			return false
		}
	}
	return found
}
