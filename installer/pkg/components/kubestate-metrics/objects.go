package kubestatemetrics

import (
	"github.com/khulnasoft/observability/installer/pkg/common"
)

var Objects = common.CompositeRenderFunc(
	clusterRole,
	clusterRoleBinding,
	deployment,
	podsecuritypolicy,
	service,
	serviceAccount,
	serviceMonitor,
)
