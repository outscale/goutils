/*
SPDX-FileCopyrightText: 2025 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package metadata

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
)

var DefaultService = NewService(http.DefaultClient)

const (
	MetadataServer = "http://169.254.169.254/latest/meta-data/"

	Hostname         = "hostname"
	Subregion        = "placement/availability-zone"
	PlacementServer  = "placement/server"
	PlacementCluster = "placement/cluster"
	InstanceID       = "instance-id"
	OMIID            = "ami-id"
	InstanceType     = "instance-type"
	DeviceMapping    = "block-device-mapping/"
	MAC              = "mac"
	Tags             = "tags"

	// NIC metadata
	NicMetadataPrefix   = "network/interfaces/macs"
	NicDeviceNumber     = "device-number"          // The number of the Ethernet device for the network interface.
	NicGatewayIPv4      = "gateway-ipv4"           // The private IP for the gateway.
	NicInterfaceID      = "interface-id"           // The ID of the network interface.
	NicLocalHostname    = "local-hostname"         // The private DNS for the network interface.
	NicLocalIP4s        = "local-ip4s"             // One or several private IPs for the network interface.
	NicAccountID        = "owner-id"               // The OUTSCALE account ID of the owner of the network interface.
	NicPublicHostname   = "public-hostname"        // The public DNS, if any, for the network interface.
	NicPublicIPv4       = "public-ipv4s"           // One or several public IPs for the network interface.
	NicSecurityGroupIDs = "security-group-ids"     // A list of security group IDs for the network interface.
	NicSecurityGroups   = "security-groups"        // A list of security group names for the network interface.
	NicSubnetID         = "subnet-id"              // The ID of the Subnet for the network interface.
	NicSubnetCIDR       = "subnet-ipv4-cidr-block" // In a Net, a range of IPs for the Subnet, in CIDR notation.
	NicNetID            = "vpc-id"                 // In a Net, the ID of the Net for the network interface.
)

func getRegion(az string) string {
	if len(az) <= 1 {
		return ""
	}
	return az[0 : len(az)-1]
}

type Placement struct {
	Subregion string `json:"availability_zone"`
	Cluster   string `json:"cluster"`
	Server    string `json:"server"`
}

func (p *Placement) GetRegion() string {
	return getRegion(p.Subregion)
}

// Metadata is the metadata returned by the metadata server.
type Metadata struct {
	Hostname      string            `json:"hostname"`
	InstanceID    string            `json:"instance_id"`
	InstanceType  string            `json:"instance_type"`
	OMIID         string            `json:"ami_id"`
	MAC           string            `json:"mac"`
	Placement     Placement         `json:"placement"`
	DeviceMapping map[string]string `json:"block_device_mapping"`
	Tags          map[string]string `json:"tags"`
}

// Service is a metadata service.
type Service struct {
	client *http.Client
}

// NewService builds a metadata service.
func NewService(client *http.Client) *Service {
	return &Service{
		client: client,
	}
}

func (s *Service) fetch(ctx context.Context, path string) (res string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, MetadataServer+path, nil)
	if err != nil {
		return "", fmt.Errorf("get metadata: %w", err)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("get metadata: %w", err)
	}
	defer func() {
		cerr := resp.Body.Close()
		if cerr != nil {
			err = cerr
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get metadata: %v returned %s", req.URL, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("get metadata: %w", err)
	}
	return string(body), nil
}

func (s *Service) GetHostname(ctx context.Context) (string, error) {
	return s.fetch(ctx, Hostname)
}

func (s *Service) GetSubregion(ctx context.Context) (string, error) {
	return s.fetch(ctx, Subregion)
}

func (s *Service) GetRegion(ctx context.Context) (string, error) {
	subregion, err := s.GetSubregion(ctx)
	if err != nil {
		return "", err
	}
	return getRegion(subregion), nil
}

func (s *Service) GetInstanceID(ctx context.Context) (string, error) {
	return s.fetch(ctx, InstanceID)
}

func (s *Service) GetOMIID(ctx context.Context) (string, error) {
	return s.fetch(ctx, OMIID)
}

func (s *Service) GetInstanceType(ctx context.Context) (string, error) {
	return s.fetch(ctx, InstanceType)
}

func (s *Service) GetMAC(ctx context.Context) (string, error) {
	return s.fetch(ctx, MAC)
}

func (s *Service) GetNicMetadata(ctx context.Context, mac, name string) (string, error) {
	return s.fetch(ctx, path.Join(NicMetadataPrefix, mac, name))
}

func (s *Service) GetPlacementCluster(ctx context.Context) (string, error) {
	return s.fetch(ctx, PlacementCluster)
}

func (s *Service) GetPlacementServer(ctx context.Context) (string, error) {
	return s.fetch(ctx, PlacementServer)
}

func (s *Service) GetDeviceMappings(ctx context.Context) (map[string]string, error) {
	return s.fetchKeyValue(ctx, DeviceMapping)
}

func (s *Service) GetDevices(ctx context.Context) ([]string, error) {
	return s.fetchList(ctx, DeviceMapping)
}

func (s *Service) GetTags(ctx context.Context) (map[string]string, error) {
	return s.fetchKeyValue(ctx, Tags)
}

func (s *Service) fetchList(ctx context.Context, p string) ([]string, error) {
	res, err := s.fetch(ctx, p)
	if err != nil {
		return nil, err
	}
	var l []string
	scan := bufio.NewScanner(strings.NewReader(res))
	for scan.Scan() {
		if err != nil {
			return nil, err
		}
		l = append(l, scan.Text())
	}
	if scan.Err() != nil {
		return nil, scan.Err()
	}
	return l, nil
}

func (s *Service) fetchKeyValue(ctx context.Context, p string) (map[string]string, error) {
	ks, err := s.fetchList(ctx, p)
	if err != nil {
		return nil, err
	}
	kv := make(map[string]string)
	for _, k := range ks {
		res, err := s.fetch(ctx, path.Join(p, k))
		if err != nil {
			return nil, err
		}
		kv[k] = res
	}
	return kv, nil
}

// Fetch fetches metadata from the metadata server.
func (s *Service) Fetch(ctx context.Context) (Metadata, error) {
	hostname, err := s.GetHostname(ctx)
	if err != nil {
		return Metadata{}, err
	}
	instanceID, err := s.GetInstanceID(ctx)
	if err != nil {
		return Metadata{}, err
	}
	az, err := s.GetSubregion(ctx)
	if err != nil {
		return Metadata{}, err
	}
	omi, err := s.GetOMIID(ctx)
	if err != nil {
		return Metadata{}, err
	}
	instanceType, err := s.GetInstanceType(ctx)
	if err != nil {
		return Metadata{}, err
	}
	mac, err := s.GetMAC(ctx)
	if err != nil {
		return Metadata{}, err
	}
	cluster, err := s.GetPlacementCluster(ctx)
	if err != nil {
		return Metadata{}, err
	}
	server, err := s.GetPlacementServer(ctx)
	if err != nil {
		return Metadata{}, err
	}
	mapping, err := s.GetDeviceMappings(ctx)
	if err != nil {
		return Metadata{}, err
	}
	tags, err := s.GetTags(ctx)
	if err != nil {
		return Metadata{}, err
	}
	return Metadata{
		Hostname:     hostname,
		InstanceID:   instanceID,
		OMIID:        omi,
		InstanceType: instanceType,
		MAC:          mac,
		Placement: Placement{
			Subregion: az,
			Cluster:   cluster,
			Server:    server,
		},
		DeviceMapping: mapping,
		Tags:          tags,
	}, nil
}

// Fetch fetches metadata from the metadata server.
func Fetch(ctx context.Context) (Metadata, error) {
	return DefaultService.Fetch(ctx)
}

// GetHostname fetches the hostname from the metadata server.
func GetHostname(ctx context.Context) (string, error) {
	return DefaultService.GetHostname(ctx)
}

// GetSubregion fetches the sub region from the metadata server.
func GetSubregion(ctx context.Context) (string, error) {
	return DefaultService.GetSubregion(ctx)
}

// GetRegion fetches the region from the metadata server.
func GetRegion(ctx context.Context) (string, error) {
	return DefaultService.GetRegion(ctx)
}

// GetInstanceID fetches the instance ID from the metadata server.
func GetInstanceID(ctx context.Context) (string, error) {
	return DefaultService.GetInstanceID(ctx)
}

// GetInstanceType fetches the instance type from the metadata server.
func GetInstanceType(ctx context.Context) (string, error) {
	return DefaultService.GetInstanceType(ctx)
}

// GetOMIID fetches the OMI ID from the metadata server.
func GetOMIID(ctx context.Context) (string, error) {
	return DefaultService.GetOMIID(ctx)
}

// GetMAC fetches the MAC from the metadata server.
func GetMAC(ctx context.Context) (string, error) {
	return DefaultService.GetMAC(ctx)
}

// GetNicMetadata returns a piece of information about a nic
func GetNicMetadata(ctx context.Context, mac, name string) (string, error) {
	return DefaultService.GetNicMetadata(ctx, mac, name)
}

// GetPlacementCluster fetches the cluster where the VM is located.
func GetPlacementCluster(ctx context.Context) (string, error) {
	return DefaultService.GetPlacementCluster(ctx)
}

// GetPlacementServer fetches the physical server where the VM is located.
func GetPlacementServer(ctx context.Context) (string, error) {
	return DefaultService.GetPlacementServer(ctx)
}

// GetDeviceMappings fetches the device mapping of the VM.
func GetDeviceMappings(ctx context.Context) (map[string]string, error) {
	return DefaultService.GetDeviceMappings(ctx)
}

// GetDevices fetches the list of devices. The list will include the root volume twice (once as root, once as ami).
func GetDevices(ctx context.Context) ([]string, error) {
	return DefaultService.GetDevices(ctx)
}

// GetTags fetches the tags of the VM.
func GetTags(ctx context.Context) (map[string]string, error) {
	return DefaultService.GetTags(ctx)
}
