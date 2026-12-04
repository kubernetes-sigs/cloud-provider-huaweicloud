/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package huaweicloud

import (
	"context"
	"errors"
	"reflect"
	"testing"

	ecsmodel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2/model"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	wpmodel "sigs.k8s.io/cloud-provider-huaweicloud/pkg/cloudprovider/huaweicloud/model"
	"sigs.k8s.io/cloud-provider-huaweicloud/pkg/config"
)

var errUnexpectedCall = errors.New("unexpected ECS call")

type lookupResult struct {
	server *ecsmodel.ServerDetail
	err    error
}

// fakeEcsClient is an in-memory EcsClientInterface used by the unit tests.
type fakeEcsClient struct {
	getByID    map[string]lookupResult
	getByName  map[string]lookupResult
	getIDs     []string
	getNames   []string
	interfaces []ecsmodel.InterfaceAttachment
	addresses  []v1.NodeAddress
}

func (f *fakeEcsClient) Get(id string) (*ecsmodel.ServerDetail, error) {
	f.getIDs = append(f.getIDs, id)
	result, ok := f.getByID[id]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "instance %s not found", id)
	}
	return result.server, result.err
}

func (f *fakeEcsClient) GetByNodeName(name string) (*ecsmodel.ServerDetail, error) {
	f.getNames = append(f.getNames, name)
	result, ok := f.getByName[name]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "instance for node %s not found", name)
	}
	return result.server, result.err
}

func (f *fakeEcsClient) GetByNodeIP(string) (*ecsmodel.ServerDetail, error) {
	return nil, errUnexpectedCall
}

func (f *fakeEcsClient) GetByNodeIPNew(string) (*wpmodel.ServerDetail, error) {
	return nil, errUnexpectedCall
}

func (f *fakeEcsClient) AssociateSecurityGroup(string, string) error { return errUnexpectedCall }

func (f *fakeEcsClient) DisassociateSecurityGroup(string, string) error { return errUnexpectedCall }

func (f *fakeEcsClient) ListInterfaces(*ecsmodel.ListServerInterfacesRequest) ([]ecsmodel.InterfaceAttachment, error) {
	return f.interfaces, nil
}

func (f *fakeEcsClient) BuildAddresses(*ecsmodel.ServerDetail, []ecsmodel.InterfaceAttachment,
	*config.NetworkingOptions) ([]v1.NodeAddress, error) {
	return f.addresses, nil
}

func testServer(id string) *ecsmodel.ServerDetail {
	return &ecsmodel.ServerDetail{
		Id:                      id,
		Status:                  "ACTIVE",
		Flavor:                  &ecsmodel.ServerFlavor{Name: "s6.large.2"},
		OSEXTAZavailabilityZone: "cn-north-4a",
	}
}

func testNode(name, providerID string) *v1.Node {
	return &v1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec:       v1.NodeSpec{ProviderID: providerID},
	}
}

func newTestInstances(client EcsClientInterface, nodeLookupMode string) *Instances {
	return &Instances{
		Basic: Basic{
			cloudConfig: &config.CloudConfig{
				AuthOpts: config.AuthOptions{Region: "cn-north-4", NodeLookupMode: nodeLookupMode},
			},
			networkingOpts: &config.NetworkingOptions{},
			ecsClient:      client,
		},
	}
}

func TestParseInstanceID(t *testing.T) {
	tests := []struct {
		name       string
		providerID string
		wantID     string
		wantErr    bool
	}{
		{
			name:       "standard provider ID",
			providerID: "huaweicloud:///i-123",
			wantID:     "i-123",
		},
		{
			name:       "provider ID with a single slash",
			providerID: "huaweicloud://i-123",
			wantID:     "i-123",
		},
		{
			name:       "bare instance ID",
			providerID: "i-123",
			wantID:     "i-123",
		},
		{
			name:       "empty provider ID",
			providerID: "",
			wantErr:    true,
		},
		{
			name:       "provider ID of another cloud",
			providerID: "aws:///i-123",
			wantErr:    true,
		},
		{
			name:       "provider ID without instance ID",
			providerID: "huaweicloud://",
			wantErr:    true,
		},
		{
			name:       "provider ID with empty instance ID",
			providerID: "huaweicloud:///",
			wantErr:    true,
		},
		{
			name:       "provider ID with a nested path",
			providerID: "huaweicloud:///i-123/subnet",
			wantErr:    true,
		},
		{
			name:       "provider ID with a trailing slash",
			providerID: "huaweicloud:///i-123/",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotID, err := parseInstanceID(tt.providerID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseInstanceID(%q) error = %v, wantErr %v", tt.providerID, err, tt.wantErr)
			}
			if gotID != tt.wantID {
				t.Errorf("parseInstanceID(%q) = %q, want %q", tt.providerID, gotID, tt.wantID)
			}
		})
	}
}

func TestGetInstanceByProviderID(t *testing.T) {
	tests := []struct {
		name       string
		providerID string
		lookup     map[string]lookupResult
		wantID     string
		wantErr    bool
		wantGetIDs []string
	}{
		{
			name:       "standard provider ID",
			providerID: "huaweicloud:///i-1",
			lookup:     map[string]lookupResult{"i-1": {server: testServer("i-1")}},
			wantID:     "i-1",
			wantGetIDs: []string{"i-1"},
		},
		{
			name:       "provider ID with a single slash",
			providerID: "huaweicloud://i-1",
			lookup:     map[string]lookupResult{"i-1": {server: testServer("i-1")}},
			wantID:     "i-1",
			wantGetIDs: []string{"i-1"},
		},
		{
			name:       "bare instance ID",
			providerID: "i-1",
			lookup:     map[string]lookupResult{"i-1": {server: testServer("i-1")}},
			wantID:     "i-1",
			wantGetIDs: []string{"i-1"},
		},
		{
			name:       "empty provider ID is rejected",
			providerID: "",
			wantErr:    true,
		},
		{
			name:       "invalid provider ID is rejected",
			providerID: "aws:///i-1",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &fakeEcsClient{getByID: tt.lookup}
			instances := newTestInstances(client, "")

			instance, err := instances.GetInstanceByProviderId(tt.providerID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetInstanceByProviderId(%q) error = %v, wantErr %v", tt.providerID, err, tt.wantErr)
			}
			if !tt.wantErr && instance.Id != tt.wantID {
				t.Errorf("GetInstanceByProviderId(%q) = %q, want %q", tt.providerID, instance.Id, tt.wantID)
			}
			if !reflect.DeepEqual(client.getIDs, tt.wantGetIDs) {
				t.Errorf("ECS Get calls = %v, want %v", client.getIDs, tt.wantGetIDs)
			}
		})
	}
}

func TestInstanceExists(t *testing.T) {
	apiUnavailable := status.Error(codes.Unavailable, "ecs api unavailable")
	notFound := status.Error(codes.NotFound, "instance not found")

	tests := []struct {
		name       string
		providerID string
		mode       string
		getByID    map[string]lookupResult
		getByName  map[string]lookupResult
		wantExists bool
		wantErr    bool
		wantGetIDs []string
		wantNames  []string
	}{
		{
			name:       "instance found by provider ID",
			providerID: "huaweicloud:///i-1",
			getByID:    map[string]lookupResult{"i-1": {server: testServer("i-1")}},
			wantExists: true,
			wantGetIDs: []string{"i-1"},
		},
		{
			name:       "deleted instance is reported as not existing",
			providerID: "huaweicloud:///i-1",
			getByID:    map[string]lookupResult{"i-1": {err: notFound}},
			wantExists: false,
			wantGetIDs: []string{"i-1"},
		},
		{
			name:       "falls back to node name when provider ID lookup fails",
			providerID: "huaweicloud:///i-1",
			getByID:    map[string]lookupResult{"i-1": {err: apiUnavailable}},
			getByName:  map[string]lookupResult{"node-1": {server: testServer("i-9")}},
			wantExists: true,
			wantGetIDs: []string{"i-1"},
			wantNames:  []string{"node-1"},
		},
		{
			name:       "provider ID only mode does not fall back to node name",
			providerID: "huaweicloud:///i-1",
			mode:       getNodeByProviderIDOnly,
			getByID:    map[string]lookupResult{"i-1": {err: apiUnavailable}},
			getByName:  map[string]lookupResult{"node-1": {server: testServer("i-9")}},
			wantExists: false,
			wantErr:    true,
			wantGetIDs: []string{"i-1"},
		},
		{
			name:       "looks up by node name when provider ID is empty",
			getByName:  map[string]lookupResult{"node-1": {server: testServer("i-2")}},
			wantExists: true,
			wantNames:  []string{"node-1"},
		},
		{
			name:       "node name lookup not found",
			getByName:  map[string]lookupResult{"node-1": {err: notFound}},
			wantExists: false,
			wantNames:  []string{"node-1"},
		},
		{
			name:      "node name lookup error is returned",
			getByName: map[string]lookupResult{"node-1": {err: apiUnavailable}},
			wantErr:   true,
			wantNames: []string{"node-1"},
		},
		{
			name:       "invalid provider ID falls back to node name",
			providerID: "aws:///i-1",
			getByName:  map[string]lookupResult{"node-1": {server: testServer("i-3")}},
			wantExists: true,
			wantNames:  []string{"node-1"},
		},
		{
			name:       "provider ID only mode rejects an invalid provider ID",
			providerID: "aws:///i-1",
			mode:       getNodeByProviderIDOnly,
			getByName:  map[string]lookupResult{"node-1": {server: testServer("i-3")}},
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &fakeEcsClient{getByID: tt.getByID, getByName: tt.getByName}
			instances := newTestInstances(client, tt.mode)

			exists, err := instances.InstanceExists(context.Background(), testNode("node-1", tt.providerID))
			if (err != nil) != tt.wantErr {
				t.Fatalf("InstanceExists() error = %v, wantErr %v", err, tt.wantErr)
			}
			if exists != tt.wantExists {
				t.Errorf("InstanceExists() = %v, want %v", exists, tt.wantExists)
			}
			if !reflect.DeepEqual(client.getIDs, tt.wantGetIDs) {
				t.Errorf("ECS Get calls = %v, want %v", client.getIDs, tt.wantGetIDs)
			}
			if !reflect.DeepEqual(client.getNames, tt.wantNames) {
				t.Errorf("ECS GetByNodeName calls = %v, want %v", client.getNames, tt.wantNames)
			}
		})
	}
}

func TestInstanceMetadata(t *testing.T) {
	apiUnavailable := status.Error(codes.Unavailable, "ecs api unavailable")
	notFound := status.Error(codes.NotFound, "instance not found")
	addresses := []v1.NodeAddress{{Type: v1.NodeInternalIP, Address: "192.168.0.10"}}

	tests := []struct {
		name             string
		providerID       string
		getByID          map[string]lookupResult
		getByName        map[string]lookupResult
		wantErr          bool
		wantProviderID   string
		wantInstanceType string
		wantZone         string
		wantGetIDs       []string
		wantNames        []string
	}{
		{
			name:             "metadata from provider ID",
			providerID:       "huaweicloud:///i-1",
			getByID:          map[string]lookupResult{"i-1": {server: testServer("i-1")}},
			wantProviderID:   "huaweicloud:///i-1",
			wantInstanceType: "s6.large.2",
			wantZone:         "cn-north-4a",
			wantGetIDs:       []string{"i-1"},
		},
		{
			name:             "provider ID with a single slash",
			providerID:       "huaweicloud://i-2",
			getByID:          map[string]lookupResult{"i-2": {server: testServer("i-2")}},
			wantProviderID:   "huaweicloud:///i-2",
			wantInstanceType: "s6.large.2",
			wantZone:         "cn-north-4a",
			wantGetIDs:       []string{"i-2"},
		},
		{
			name:             "metadata from node name when provider ID is empty",
			getByName:        map[string]lookupResult{"node-1": {server: testServer("i-3")}},
			wantProviderID:   "huaweicloud:///i-3",
			wantInstanceType: "s6.large.2",
			wantZone:         "cn-north-4a",
			wantNames:        []string{"node-1"},
		},
		{
			name:             "falls back to node name when provider ID lookup fails",
			providerID:       "huaweicloud:///i-4",
			getByID:          map[string]lookupResult{"i-4": {err: apiUnavailable}},
			getByName:        map[string]lookupResult{"node-1": {server: testServer("i-4")}},
			wantProviderID:   "huaweicloud:///i-4",
			wantInstanceType: "s6.large.2",
			wantZone:         "cn-north-4a",
			wantGetIDs:       []string{"i-4"},
			wantNames:        []string{"node-1"},
		},
		{
			name:             "falls back to node name when instance is not found",
			providerID:       "huaweicloud:///i-5",
			getByID:          map[string]lookupResult{"i-5": {err: notFound}},
			getByName:        map[string]lookupResult{"node-1": {server: testServer("i-5")}},
			wantProviderID:   "huaweicloud:///i-5",
			wantInstanceType: "s6.large.2",
			wantZone:         "cn-north-4a",
			wantGetIDs:       []string{"i-5"},
			wantNames:        []string{"node-1"},
		},
		{
			name:       "returns error when both lookups fail",
			providerID: "huaweicloud:///i-6",
			getByID:    map[string]lookupResult{"i-6": {err: apiUnavailable}},
			getByName:  map[string]lookupResult{"node-1": {err: apiUnavailable}},
			wantErr:    true,
			wantGetIDs: []string{"i-6"},
			wantNames:  []string{"node-1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &fakeEcsClient{getByID: tt.getByID, getByName: tt.getByName, addresses: addresses}
			instances := newTestInstances(client, "")

			metadata, err := instances.InstanceMetadata(context.Background(), testNode("node-1", tt.providerID))
			if (err != nil) != tt.wantErr {
				t.Fatalf("InstanceMetadata() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}

			if metadata.ProviderID != tt.wantProviderID {
				t.Errorf("ProviderID = %q, want %q", metadata.ProviderID, tt.wantProviderID)
			}
			if metadata.InstanceType != tt.wantInstanceType {
				t.Errorf("InstanceType = %q, want %q", metadata.InstanceType, tt.wantInstanceType)
			}
			if metadata.Zone != tt.wantZone {
				t.Errorf("Zone = %q, want %q", metadata.Zone, tt.wantZone)
			}
			if metadata.Region != "cn-north-4" {
				t.Errorf("Region = %q, want %q", metadata.Region, "cn-north-4")
			}
			if !reflect.DeepEqual(metadata.NodeAddresses, addresses) {
				t.Errorf("NodeAddresses = %v, want %v", metadata.NodeAddresses, addresses)
			}
			if !reflect.DeepEqual(client.getIDs, tt.wantGetIDs) {
				t.Errorf("ECS Get calls = %v, want %v", client.getIDs, tt.wantGetIDs)
			}
			if !reflect.DeepEqual(client.getNames, tt.wantNames) {
				t.Errorf("ECS GetByNodeName calls = %v, want %v", client.getNames, tt.wantNames)
			}
		})
	}
}
