package metadata

import (
	"context"

	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
)

// SetProfileDefaults is a profile option that fetches the region from the metadata server if not already set.
func SetProfileDefaults(ctx context.Context) func(*profile.Options) error {
	return profile.WithDefaultRegion(func() (string, error) {
		return GetRegion(ctx)
	})
}
