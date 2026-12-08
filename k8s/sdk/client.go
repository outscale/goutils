/*
SPDX-FileCopyrightText: 2025 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package sdk

import (
	"context"
	"errors"
	"fmt"

	"dario.cat/mergo"
	"github.com/outscale/goutils/k8s/log"
	"github.com/outscale/osc-sdk-go/services/metadata/v3"
	"github.com/outscale/osc-sdk-go/services/osc/v3"
	"github.com/outscale/osc-sdk-go/v3/pkg/middleware"
	"github.com/outscale/osc-sdk-go/v3/pkg/options"
	"github.com/outscale/osc-sdk-go/v3/pkg/profile"
)

// NewSDKClient builds a new SDK client, querying the metadata server is OSC_REGION is not set,
// configuring backoff & ratelimiter based on opts, and checking credentials.
func NewSDKClient(ctx context.Context, ua string, opts ...Options) (*profile.Profile, *osc.Client, error) {
	metadataClient, err := NewMetadataClient(ctx, ua, opts...)
	if err != nil {
		return nil, nil, err
	}
	prof, err := profile.NewWith(metadata.WithDefaultRegionFromMetadata(ctx, metadataClient))
	if err != nil {
		return nil, nil, fmt.Errorf("load config: %w", err)
	}
	if prof.AccessKey == "" || prof.SecretKey == "" {
		return nil, nil, errors.New("OSC_ACCESS_KEY/OSC_SECRET_KEY are required")
	}
	lg := log.OAPILogger{}
	copts := []middleware.MiddlewareChainOption{options.WithUseragent(ua), options.WithLogging(lg)}
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
		// no default is set on RetryCount, it might be valid to run without backoff.
		// ratelimiter is always configured. 0 values will be replaced by defaults.
		err = mergo.Merge(&opt, Options{
			RateLimit:    DefaultRateLimit,
			RetryWaitMin: DefaultRetryWaitMin,
			RetryWaitMax: DefaultRetryWaitMax,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("unable to set OAPI SDK options: %w", err)
		}
		copts = append(copts, opt.middleware()...)
	}
	client, err := osc.NewClient(prof, copts...)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to initialize OAPI client: %w", err)
	}
	if !opt.NoCheckAuth {
		if err := CheckCredentials(ctx, client); err != nil {
			return nil, nil, err
		}
	}
	return prof, client, nil
}
