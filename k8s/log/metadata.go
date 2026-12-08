package log

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/outscale/goutils/sdk/ptr"
	"github.com/outscale/goutils/sdk/sanitize"
	"k8s.io/klog/v2"
)

type MetadataLogger struct{}

func (MetadataLogger) Request(ctx context.Context, req any)   {}
func (MetadataLogger) Response(ctx context.Context, resp any) {}

func (l MetadataLogger) RequestHttp(ctx context.Context, req *http.Request) {
	logger := klog.FromContext(ctx).WithCallDepth(1)
	if !logger.V(5).Enabled() {
		return
	}
	logger.Info("Metadata request", "metadata", ptr.From(req.URL).Path)
}

func (l MetadataLogger) ResponseHttp(ctx context.Context, resp *http.Response, d time.Duration) {
	logger := klog.FromContext(ctx).WithCallDepth(1)
	if resp.StatusCode < 300 && !logger.V(5).Enabled() {
		return
	}
	resp = sanitize.HTTPResponse(resp) //nolint:bodyclose
	body, err := cleanBody(resp.Body)
	if err != nil {
		l.Error(ctx, fmt.Errorf("log response: %w", err))
		return
	}
	call := ptr.From(resp.Request.URL).Path
	switch {
	case resp.StatusCode > 299:
		logger.V(3).Info("Metadata error response: "+body, "metadata", call, "http_status", resp.Status, "duration", d)
	case logger.V(5).Enabled(): // no error
		// do not truncate response in level 6
		if !logger.V(6).Enabled() {
			body = truncatedBody(body)
		}
		logger.Info("Metadata response: "+body, "metadata", call, "duration", d)
	}
}

func (MetadataLogger) Error(ctx context.Context, err error) {
	logger := klog.FromContext(ctx).WithCallDepth(1)
	logger.V(3).Error(err, "Metadata error")
}
