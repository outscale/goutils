package mocks_metadata

import (
	"net/http"
	"path"
	"strings"
	"testing"

	"github.com/jarcoal/httpmock"
	"github.com/outscale/osc-sdk-go/services/metadata/v3"
	"github.com/outscale/osc-sdk-go/v3/pkg/middleware"
	"github.com/stretchr/testify/require"
)

// NewClient returns a metadata client based on a HTTP mock.
func NewClient(t *testing.T) *metadata.Client {
	t.Helper()
	mockClient := &http.Client{Transport: http.DefaultTransport.(*http.Transport).Clone()}
	httpmock.ActivateNonDefault(mockClient)
	c, err := metadata.NewClient(middleware.WithBaseTransport(mockClient.Transport))
	require.NoError(t, err)
	t.Cleanup(func() {
		httpmock.DeactivateNonDefault(mockClient)
	})
	return c
}

func mock(k, v string) {
	httpmock.RegisterResponder(http.MethodGet, metadata.MetadataServer+k,
		httpmock.NewStringResponder(200, v))
}

func MockSubRegion(az string) {
	mock(metadata.Subregion, az)
}

func MockInstanceID(id string) {
	mock(metadata.InstanceID, id)
}

func MockMAC(mac string) {
	mock(metadata.MAC, mac)
}

func MockNIC(mac, account, net string) {
	MockMAC(mac)
	mock(path.Join(metadata.NicMetadataPrefix, mac, metadata.NicNetID), net)
	mock(path.Join(metadata.NicMetadataPrefix, mac, metadata.NicAccountID), account)
}

func MockDevideMappings(mappings map[string]string) {
	if mappings == nil {
		mappings = map[string]string{}
	}
	mappings["root"] = "/dev/sda1"
	mappings["ami"] = "/dev/sda1"
	lst := make([]string, 0, len(mappings))
	for k, v := range mappings {
		mock(path.Join(metadata.DeviceMapping, k), v)
		lst = append(lst, k)
	}
	mock(metadata.DeviceMapping, strings.Join(lst, "\n"))
}
