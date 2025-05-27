// Copyright 2019 Yunion
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package compute

import (
	"yunion.io/x/onecloud/pkg/apis"
)

const (
	EIP_DNAT_STATUS_CREATING      = "creating"      // 创建中
	EIP_DNAT_STATUS_CREATE_FAILE  = "create_failed" // 创建失败
	EIP_DNAT_STATUS_PENDING       = "pending"       // 创建pending
	EIP_DNAT_STATUS_AVAILABLE     = "available"     // 创建成功
	EIP_DNAT_STATUS_DELETING      = "deleting"      // 删除中
	EIP_DNAT_STATUS_DELETE_FAILED = "delete_failed" // 删除失败
	EIP_DNAT_STATUS_DELETED       = "deleted"       // 删除成功
)

type ElasticipDnatCreateInput struct {
	apis.VirtualResourceCreateInput

	CloudregionId string `json:"cloudregion_id"`
	// swagger:ignore
	Cloudregion string `json:"cloudregion" yunion-deprecated-by:"cloudregion_id"`
	// swagger:ignore
	Region string `json:"region" yunion-deprecated-by:"cloudregion_id"`
	// swagger:ignore
	RegionId string `json:"region_id" yunion-deprecated-by:"cloudregion_id"`

	EipId        string `json:"eip_id"`
	ExternalPort int    `json:"external_port"`
	VpcId        string `json:"vpc_id"`
	ServerId     string `json:"server_id"`
	InternalIP   string `json:"internal_ip"`
	InternalPort int    `json:"internal_port"`
	IpProtocol   string `json:"ip_protocol"`
}
type EipDnatUpdateInput struct {
	apis.VirtualResourceBaseUpdateInput

	VpcId        string `json:"vpc_id"`
	InternalIP   string `json:"internal_ip"`
	InternalPort int    `json:"internal_port"`
}
type ElasticipDnatDetails struct {
	apis.VirtualResourceDetails
	ManagedResourceInfo
	CloudregionResourceInfo

	SElasticipDnat
}

type ElasticipDnatListInput struct {
	apis.SharableVirtualResourceListInput
	ManagedResourceListInput

	EipId        string `json:"eip_id"`
	ExternalPort int    `json:"external_port"`
	VpcId        string `json:"vpc_id"`
	ServerId     string `json:"server_id"`
}

type ElasticipDnatShortDesc struct {
	ExternalIp   string `json:"external_ip"`
	ExternalPort int    `json:"external_port"`
	IpProtocol   string `json:"ip_protocol"`
	InternalIP   string `json:"internal_ip"`
	InternalPort int    `json:"internal_port"`
}
