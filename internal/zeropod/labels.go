// Package zeropod defines the labels and annotations shared by the zeropod
// controller and the CNPG-I reconciler hooks.
package zeropod

const (
	StatusLabelPrefix = "status.zeropod.ctrox.dev/"
	StatusScaledDown  = "SCALED_DOWN"
	StatusRunning     = "RUNNING"

	AnnotationPortsMap        = "zeropod.ctrox.dev/ports-map"
	AnnotationFencedInstances = "cnpg.io/fencedInstances"

	LabelCluster    = "cnpg.io/cluster"
	LabelPodRole    = "cnpg.io/podRole"
	LabelPoolerName = "cnpg.io/poolerName"

	PodRoleInstance = "instance"
	PodRolePooler   = "pooler"
)
