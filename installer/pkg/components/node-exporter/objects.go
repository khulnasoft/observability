package nodeexporter

import (
	"github.com/khulnasoft/observability/installer/pkg/common"
)

var Objects = common.CompositeRenderFunc(
	clusterRole,
	clusterRoleBinding,
	daemonset,
	podsecuritypolicy,
	service,
	serviceAccount,
	serviceMonitor,
)
