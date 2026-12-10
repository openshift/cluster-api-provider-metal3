//go:build tools

// This file keeps setup-envtest in the module graph so it can be vendored
// separately from hack/tools. Sharing that module upgrades dependencies that
// release-4.15's kustomize build cannot compile.
package tools

import (
	_ "sigs.k8s.io/controller-runtime/tools/setup-envtest"
)
