//go:build !linux

package telemetry

import "context"

// NewSystemHardwareSource returns an empty source on platforms where Linux
// cgroup/process-environment metrics are not available. The collector persists
// nulls rather than substituting host or fabricated values.
func NewSystemHardwareSource(string) HardwareSource {
	return unsupportedHardwareSource{}
}

type unsupportedHardwareSource struct{}

func (unsupportedHardwareSource) Read(context.Context) (HardwareReading, error) {
	return HardwareReading{}, nil
}
