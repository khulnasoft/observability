package kubernetes

import (
	"github.com/khulnasoft/observability/installer/pkg/common"
)

var Objects = common.CompositeRenderFunc(
	serviceMonitorAPIServer,
	serviceMonitorKubelet,
)
