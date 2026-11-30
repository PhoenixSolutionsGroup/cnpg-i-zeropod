package reconcilerhooks

import (
	"context"
	"encoding/json"
	"testing"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	cnpgiReconciler "github.com/cloudnative-pg/cnpg-i/pkg/reconciler"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/cnpg-i-zeropod/cnpg-i-zeropod/internal/zeropod"
)

func newScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatalf("adding client-go scheme: %v", err)
	}
	if err := cnpgv1.AddToScheme(scheme); err != nil {
		t.Fatalf("adding CNPG scheme: %v", err)
	}
	return scheme
}

func clusterDefinition(t *testing.T, cluster *cnpgv1.Cluster) []byte {
	t.Helper()
	data, err := json.Marshal(cluster)
	if err != nil {
		t.Fatalf("marshaling cluster: %v", err)
	}
	return data
}

func instancePod(name, clusterName, phase string) *corev1.Pod {
	labels := map[string]string{
		zeropod.LabelCluster: clusterName,
		zeropod.LabelPodRole: zeropod.PodRoleInstance,
	}
	if phase != "" {
		labels[zeropod.StatusLabelPrefix+"postgres"] = phase
	}
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: "database",
			Labels:    labels,
		},
	}
}

func preRequest(t *testing.T, instances int) *cnpgiReconciler.ReconcilerHooksRequest {
	t.Helper()
	cluster := &cnpgv1.Cluster{
		ObjectMeta: metav1.ObjectMeta{Name: "pg", Namespace: "database"},
		Spec:       cnpgv1.ClusterSpec{Instances: instances},
	}
	return &cnpgiReconciler.ReconcilerHooksRequest{
		ClusterDefinition: clusterDefinition(t, cluster),
	}
}

func TestGetCapabilitiesAdvertisesClusterReconciler(t *testing.T) {
	result, err := (&Implementation{}).GetCapabilities(
		context.Background(),
		&cnpgiReconciler.ReconcilerHooksCapabilitiesRequest{},
	)
	if err != nil {
		t.Fatalf("GetCapabilities: %v", err)
	}
	if len(result.GetReconcilerCapabilities()) != 1 {
		t.Fatalf("expected one capability, got %d", len(result.GetReconcilerCapabilities()))
	}
	if got := result.GetReconcilerCapabilities()[0].GetKind(); got != cnpgiReconciler.ReconcilerHooksCapability_KIND_CLUSTER {
		t.Fatalf("expected KIND_CLUSTER, got %v", got)
	}
}

func TestPreRequeuesWhenAllInstancesAreScaledDown(t *testing.T) {
	impl := New(Deps{
		Client: fake.NewClientBuilder().
			WithScheme(newScheme(t)).
			WithObjects(instancePod("pg-1", "pg", zeropod.StatusScaledDown)).
			Build(),
		RequeueAfter: 42,
	})

	result, err := impl.Pre(context.Background(), preRequest(t, 1))
	if err != nil {
		t.Fatalf("Pre: %v", err)
	}
	if got := result.GetBehavior(); got != cnpgiReconciler.ReconcilerHooksResult_BEHAVIOR_REQUEUE {
		t.Fatalf("expected BEHAVIOR_REQUEUE, got %v", got)
	}
	if got := result.GetRequeueAfter(); got != 42 {
		t.Fatalf("expected requeue after 42, got %d", got)
	}
}

func TestPreContinuesWhenAnInstanceIsRunning(t *testing.T) {
	impl := New(Deps{
		Client: fake.NewClientBuilder().
			WithScheme(newScheme(t)).
			WithObjects(
				instancePod("pg-1", "pg", zeropod.StatusScaledDown),
				instancePod("pg-2", "pg", zeropod.StatusRunning),
			).
			Build(),
	})

	result, err := impl.Pre(context.Background(), preRequest(t, 2))
	if err != nil {
		t.Fatalf("Pre: %v", err)
	}
	if got := result.GetBehavior(); got != cnpgiReconciler.ReconcilerHooksResult_BEHAVIOR_CONTINUE {
		t.Fatalf("expected BEHAVIOR_CONTINUE, got %v", got)
	}
}

func TestPreContinuesWhenInstanceIsMissing(t *testing.T) {
	impl := New(Deps{
		Client: fake.NewClientBuilder().
			WithScheme(newScheme(t)).
			WithObjects(instancePod("pg-1", "pg", zeropod.StatusScaledDown)).
			Build(),
	})

	result, err := impl.Pre(context.Background(), preRequest(t, 2))
	if err != nil {
		t.Fatalf("Pre: %v", err)
	}
	if got := result.GetBehavior(); got != cnpgiReconciler.ReconcilerHooksResult_BEHAVIOR_CONTINUE {
		t.Fatalf("expected BEHAVIOR_CONTINUE, got %v", got)
	}
}

func TestPreContinuesWhenPodHasNoZeropodStatus(t *testing.T) {
	impl := New(Deps{
		Client: fake.NewClientBuilder().
			WithScheme(newScheme(t)).
			WithObjects(instancePod("pg-1", "pg", "")).
			Build(),
	})

	result, err := impl.Pre(context.Background(), preRequest(t, 1))
	if err != nil {
		t.Fatalf("Pre: %v", err)
	}
	if got := result.GetBehavior(); got != cnpgiReconciler.ReconcilerHooksResult_BEHAVIOR_CONTINUE {
		t.Fatalf("expected BEHAVIOR_CONTINUE, got %v", got)
	}
}

func TestNewUsesDefaultRequeueWhenUnset(t *testing.T) {
	t.Setenv(requeueAfterEnv, "")
	impl := New(Deps{Client: fake.NewClientBuilder().WithScheme(newScheme(t)).Build()})
	if impl.requeueAfter != defaultRequeueAfterSeconds {
		t.Fatalf("expected default %d, got %d", defaultRequeueAfterSeconds, impl.requeueAfter)
	}
}
