package probers

import "github.com/khulnasoft/observability/installer/pkg/common"

var Objects = common.CompositeRenderFunc(
	deployment,
	service,
	serviceMonitor,
)
