/*
SPDX-FileCopyrightText: 2025 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package sdk

import (
	"context"
	"fmt"

	"dario.cat/mergo"
	"github.com/outscale/goutils/k8s/log"
	"github.com/outscale/osc-sdk-go/services/metadata/v3"
	"github.com/outscale/osc-sdk-go/v3/pkg/middleware"
	"github.com/outscale/osc-sdk-go/v3/pkg/options"
)

// NewMetadataClient builds a new metadata client.
func NewMetadataClient(ctx context.Context, ua string, opts ...Options) (metadata.ClientInterface, error) {
	lg := log.MetadataLogger{}
	copts := []middleware.MiddlewareChainOption{options.WithUseragent(ua), options.WithLogging(lg)}
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
		// no default is set on RetryCount, it might be valid to run without backoff.
		// ratelimiter is always configured. 0 values will be replaced by defaults.
		err := mergo.Merge(&opt, Options{
			RateLimit:    DefaultRateLimit,
			RetryWaitMin: DefaultRetryWaitMin,
			RetryWaitMax: DefaultRetryWaitMax,
		})
		if err != nil {
			return nil, fmt.Errorf("unable to set metadata SDK options: %w", err)
		}
		copts = append(copts, opt.middleware()...)
	}
	client, err := metadata.NewClient(copts...)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize metadata client: %w", err)
	}
	return client, nil
}
