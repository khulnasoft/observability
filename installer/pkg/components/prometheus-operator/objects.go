package prometheusoperator

import (
	"github.com/khulnasoft/observability/installer/pkg/common"
)

var Objects = common.CompositeRenderFunc(
	service,
	deployment,
	serviceAccount,
	clusterRole,
	clusterRoleBinding,
	serviceMonitor,
)
