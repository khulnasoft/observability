package alertmanager

import (
	"github.com/khulnasoft/observability/installer/pkg/common"
)

var Objects = common.CompositeRenderFunc(
	alertmanager,
	configSecret,
	role,
	roleBinding,
	service,
	serviceAccount,
	serviceMonitor,
)
