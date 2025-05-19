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
	"yunion.io/x/onecloud/pkg/mcclient/modulebase"
	"yunion.io/x/onecloud/pkg/mcclient/modules"
)

var (
	ElasticipDnats modulebase.ResourceManager
)

func init() {
	ElasticipDnats = modules.NewComputeManager("eip_dnat", "eip_dnats",
		[]string{"ID", "Name",
			"Eip_ID", "External_IP", "External_Port", "Ip_Protocol",
			"Vpc_ID", "Vpc", "Internal_IP", "Internal_Port"},
		[]string{})

	modules.RegisterCompute(&ElasticipDnats)
}
