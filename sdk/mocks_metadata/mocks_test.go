package mocks_metadata_test

import (
	"testing"

	"github.com/outscale/goutils/sdk/mocks_metadata"
	"github.com/outscale/osc-sdk-go/services/metadata/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockSubregion(t *testing.T) {
	c := mocks_metadata.NewClient(t)

	mocks_metadata.MockSubRegion("foo")

	az, err := c.GetSubregion(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "foo", az)
}

func TestMockInstanceID(t *testing.T) {
	c := mocks_metadata.NewClient(t)

	mocks_metadata.MockInstanceID("foo")

	az, err := c.GetInstanceID(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "foo", az)
}

func TestMockDeviceMapping(t *testing.T) {
	t.Run("no existing devices", func(t *testing.T) {
		c := mocks_metadata.NewClient(t)

		mocks_metadata.MockDevideMappings(nil)

		mappings, err := c.GetDeviceMappings(t.Context())
		require.NoError(t, err)
		assert.Equal(t, map[string]string{
			"ami":  "/dev/sda1",
			"root": "/dev/sda1",
		}, mappings)
	})
	t.Run("existing devices", func(t *testing.T) {
		c := mocks_metadata.NewClient(t)

		mocks_metadata.MockDevideMappings(map[string]string{
			"ebs0": "/dev/xvda",
			"ebs1": "/dev/xvdb",
		})

		mappings, err := c.GetDeviceMappings(t.Context())
		require.NoError(t, err)
		assert.Equal(t, map[string]string{
			"ami":  "/dev/sda1",
			"root": "/dev/sda1",
			"ebs0": "/dev/xvda",
			"ebs1": "/dev/xvdb",
		}, mappings)
	})
}

func TestMockNic(t *testing.T) {
	c := mocks_metadata.NewClient(t)

	mocks_metadata.MockNIC("mac-foo", "account-foo", "vpc-foo")

	mac, err := c.GetMAC(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "mac-foo", mac)

	account, err := c.GetNicMetadata(t.Context(), mac, metadata.NicAccountID)
	require.NoError(t, err)
	assert.Equal(t, "account-foo", account)
	net, err := c.GetNicMetadata(t.Context(), mac, metadata.NicNetID)
	require.NoError(t, err)
	assert.Equal(t, "vpc-foo", net)
}
