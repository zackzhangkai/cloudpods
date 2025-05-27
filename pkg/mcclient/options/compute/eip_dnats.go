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
	"yunion.io/x/jsonutils"

	"yunion.io/x/onecloud/pkg/mcclient/options"
)

type EipDnatListOptions struct {
	options.BaseListOptions

	EipId        string `help:"Filter eip dnat by eip_id"`
	ExternalPort int    `help:"Filter eip dnat by external_port"`
	VpcId        string `help:"Filter eip dnat by vpc_id"`
	ServerId     string `help:"server id"`
}

func (opts *EipDnatListOptions) Params() (jsonutils.JSONObject, error) {
	return options.ListStructToParams(opts)
}

type EipDnatCreateOptions struct {
	options.BaseCreateOptions
	Manager *string `help:"cloud provider"`
	Region  *string `help:"cloud region"`

	EipId        *string `help:"eip id"`
	ExternalPort *int    `help:"eip port"`
	VpcId        *string `help:"vpc id"`
	ServerId     *string `help:"server id"`
	InternalIP   *string `help:"internal ip"`
	InternalPort *int    `help:"internal port"`
	IpProtocol   *string `help:"protocol(udp/tcp)"`
}

func (opts *EipDnatCreateOptions) Params() (jsonutils.JSONObject, error) {
	return jsonutils.Marshal(opts), nil
}

type EipDnatUpdateOptions struct {
	options.BaseUpdateOptions
	VpcId        *string `help:"vpc id"`
	InternalIP   *string `help:"internal ip"`
	InternalPort *int    `help:"internal port"`
}

func (opts *EipDnatUpdateOptions) Params() (jsonutils.JSONObject, error) {
	return jsonutils.Marshal(opts), nil
}
