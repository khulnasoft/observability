package prometheus

import (
	"github.com/khulnasoft/observability/installer/pkg/common"
)

var Objects = common.CompositeRenderFunc(
	clusterRole,
	clusterRoleBinding,
	prometheus,
	role,
	roleBinding,
	extraNamespaceRoles,
	extraNamespaceRoleBindings,
	service,
	serviceAccount,
	serviceMonitor,
)
