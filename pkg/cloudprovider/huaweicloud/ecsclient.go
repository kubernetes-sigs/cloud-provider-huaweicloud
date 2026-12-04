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
	ecsmodel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2/model"
	"k8s.io/api/core/v1"

	wpmodel "sigs.k8s.io/cloud-provider-huaweicloud/pkg/cloudprovider/huaweicloud/model"
	"sigs.k8s.io/cloud-provider-huaweicloud/pkg/config"
)

// EcsClientInterface is the subset of the ECS API used by the cloud provider.
// It is implemented by *wrapper.EcsClient and makes the instance lookup logic
// testable with a fake implementation.
type EcsClientInterface interface {
	Get(id string) (*ecsmodel.ServerDetail, error)
	GetByNodeName(name string) (*ecsmodel.ServerDetail, error)
	GetByNodeIP(privateIP string) (*ecsmodel.ServerDetail, error)
	GetByNodeIPNew(privateIP string) (*wpmodel.ServerDetail, error)
	ListInterfaces(req *ecsmodel.ListServerInterfacesRequest) ([]ecsmodel.InterfaceAttachment, error)
	BuildAddresses(server *ecsmodel.ServerDetail, interfaces []ecsmodel.InterfaceAttachment,
		networkingOpts *config.NetworkingOptions) ([]v1.NodeAddress, error)
	AssociateSecurityGroup(instanceID, securityGroupID string) error
	DisassociateSecurityGroup(instanceID, securityGroupID string) error
}
