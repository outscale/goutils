package log_test

import (
	"flag"
	"net/http"
	"strings"
	"testing"

	"github.com/outscale/goutils/k8s/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/klog/v2"
)

func TestMetadata(t *testing.T) {
	fs := &flag.FlagSet{}
	klog.InitFlags(fs)
	err := fs.Parse([]string{"-v", "5", "-logtostderr=false", "-skip_headers"})
	require.NoError(t, err)
	log := log.MetadataLogger{}
	t.Run("RequestHttp logs GET requests without panicking", func(t *testing.T) {
		buf := strings.Builder{}
		ctx := klog.NewContext(t.Context(), klog.Background())
		klog.SetOutput(&buf)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.com/foo/bar", nil)
		require.NoError(t, err)
		log.RequestHttp(ctx, req)
		klog.Flush()
		assert.Equal(t, `"Metadata request" metadata="/foo/bar"
`, buf.String())
	})
}
