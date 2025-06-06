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

package tasks

import (
	"context"

	"yunion.io/x/jsonutils"
	api "yunion.io/x/onecloud/pkg/apis/compute"
	"yunion.io/x/onecloud/pkg/cloudcommon/db"
	"yunion.io/x/onecloud/pkg/cloudcommon/db/taskman"
	"yunion.io/x/onecloud/pkg/cloudcommon/notifyclient"
	"yunion.io/x/onecloud/pkg/compute/models"
	"yunion.io/x/onecloud/pkg/util/logclient"
	"yunion.io/x/pkg/errors"
)

type EipDnatCreateTask struct {
	taskman.STask
}

func init() {
	taskman.RegisterTask(EipDnatCreateTask{})
}

func (self *EipDnatCreateTask) OnInit(ctx context.Context, obj db.IStandaloneModel, data jsonutils.JSONObject) {
	eipDnat := obj.(*models.SElasticipDnat)
	interIp := eipDnat.InternalIP
	eip, err := eipDnat.GetEip()
	if err != nil {
		self.taskFailed(ctx, eipDnat, errors.Wrapf(err, "GetEip"))
		return
	}
	if eipDnat.ServerId != "" {
		server, err := eipDnat.GetServer()
		if err != nil {
			self.taskFailed(ctx, eipDnat, errors.Wrapf(err, "GetServer"))
			return
		}
		interIp = server.GetPrivateIPs()[0]
	}
	_, err = db.Update(eipDnat, func() error {
		eipDnat.ExternalIP = eip.IpAddr
		eipDnat.InternalIP = interIp
		return nil
	})
	if err != nil {
		self.taskFailed(ctx, eipDnat, errors.Wrapf(err, "db failed"))
		return
	}

	if len(eipDnat.ManagerId) == 0 {
		self.taskComplete(ctx, eipDnat)
		return
	}

	eipDnat.SetStatus(ctx, self.UserCred, api.EIP_DNAT_STATUS_PENDING, "")

	region, err := eipDnat.GetRegion()
	if err != nil {
		self.taskFailed(ctx, eipDnat, errors.Wrapf(err, "GetRegion"))
		return
	}
	self.SetStage("taskComplete", nil)
	err = region.GetDriver().RequestCreateEipDnat(ctx, self.UserCred, region, eipDnat, self)
	if err != nil {
		self.taskFailed(ctx, eipDnat, errors.Wrapf(err, "RequestCreateEipDnat"))
		return
	}
}

func (self *EipDnatCreateTask) taskComplete(ctx context.Context, eipDnat *models.SElasticipDnat) {
	logclient.AddActionLogWithStartable(self, eipDnat, logclient.ACT_CREATE, nil, self.UserCred, true)
	notifyclient.EventNotify(ctx, self.UserCred, notifyclient.SEventNotifyParam{
		Obj:    eipDnat,
		Action: notifyclient.ActionCreate,
	})
	eipDnat.SetStatus(ctx, self.GetUserCred(), api.EIP_DNAT_STATUS_AVAILABLE, "")
	self.SetStageComplete(ctx, nil)
}

func (self *EipDnatCreateTask) taskFailed(ctx context.Context, eipDnat *models.SElasticipDnat, err error) {
	eipDnat.SetStatus(ctx, self.GetUserCred(), api.EIP_DNAT_STATUS_CREATE_FAILE, err.Error())
	db.OpsLog.LogEvent(eipDnat, db.ACT_CREATE, eipDnat.GetShortDesc(ctx), self.GetUserCred())
	logclient.AddActionLogWithContext(ctx, eipDnat, logclient.ACT_CREATE, err, self.UserCred, false)
	self.SetStageFailed(ctx, jsonutils.NewString(err.Error()))
}
