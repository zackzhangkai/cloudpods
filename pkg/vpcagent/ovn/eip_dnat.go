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

package ovn

import (
	"context"
	"fmt"
	"yunion.io/x/log"
	apis "yunion.io/x/onecloud/pkg/apis/compute"
	agentmodels "yunion.io/x/onecloud/pkg/vpcagent/models"
	"yunion.io/x/ovsdb/schema/ovn_nb"
	"yunion.io/x/ovsdb/types"
	"yunion.io/x/pkg/utils"
)

const (
	policyRoutePriority = 100
)

func (keeper *OVNNorthboundKeeper) ClaimVpcEipDnat(ctx context.Context, vpc *agentmodels.Vpc) error {
	log.Infof("ClaimVpcEipDnat for vpc %s", vpc.Id)

	var args, vpcFoundedPrIds, needUnbindPrIds []string
	var irows []types.IRow
	lrName := vpcExtLrName(vpc.Id)
	ocVersion := fmt.Sprintf("%s.%d", vpc.UpdatedAt, vpc.UpdateVersion)

	vpcExistedPrIds := getVpcPolicyRouteIds(&keeper.DB, vpc)

	for _, ed := range vpc.EipDnats {
		irows = append(irows, &ovn_nb.LogicalRouterPolicy{
			Priority: policyRoutePriority,
			Match: fmt.Sprintf("%s && %s.src == %d && ip4.src == %s",
				ed.IpProtocol, ed.IpProtocol, ed.InternalPort, ed.InternalIP),
			Action:  "reroute",
			Nexthop: ptr(apis.VpcEipGatewayIP3().String()),
		})
	}

	irowsFound := make([]types.IRow, 0, len(irows))
	for i, irow := range irows {
		irowFound := keeper.DB.FindOneMatchNonZeros(irow)
		if irowFound != nil {
			irowsFound = append(irowsFound, irowFound)
			vpcFoundedPrIds = append(vpcFoundedPrIds, irowFound.OvsdbUuid())
			if !utils.IsInStringArray(irowFound.OvsdbUuid(), vpcExistedPrIds) {
				args = append(args, "--", "add", "Logical_Router", lrName, "policies", irowFound.OvsdbUuid())
			}
		} else {
			ref := fmt.Sprintf("pr-%d", i)
			args = append(args, ovnCreateArgs(irow, ref)...)
			args = append(args, "--", "add", "Logical_Router", lrName, "policies", "@"+ref)
		}
	}
	for _, pr := range vpcExistedPrIds {
		if !utils.IsInStringArray(pr, vpcFoundedPrIds) {
			needUnbindPrIds = append(needUnbindPrIds, pr)
		}
	}
	for _, pr := range needUnbindPrIds {
		args = append(args, "--", "remove", "Logical_Router", lrName, "policies", pr)
	}

	for _, irowFound := range irowsFound {
		if irowFound.HasExternalIds() {
			irowFound.SetExternalId(externalKeyOcVersion, ocVersion)
		}
	}

	if len(args) > 0 {
		return keeper.cli.Must(ctx, "ClaimVpcEipDnat", args)
	}
	return nil
}

func getVpcPolicyRouteIds(db *ovn_nb.OVNNorthbound, vpc *agentmodels.Vpc) []string {
	for i := range db.LogicalRouter {
		row := db.LogicalRouter[i]
		if types.MatchStringIfNonZero(row.Name, vpcExtLrName(vpc.Id)) {
			return row.Policies
		}
	}
	return nil
}
