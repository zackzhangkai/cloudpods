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
	"os/exec"
	"time"

	"yunion.io/x/jsonutils"
	"yunion.io/x/log"
	"yunion.io/x/pkg/errors"

	"yunion.io/x/onecloud/pkg/cloudcommon/types"
	"yunion.io/x/onecloud/pkg/mcclient"
)

type SBaremetalServerStartTask struct {
	SBaremetalTaskBase
}

func NewBaremetalServerStartTask(
	userCred mcclient.TokenCredential,
	baremetal IBaremetal,
	taskId string,
	data jsonutils.JSONObject,
) ITask {
	task := &SBaremetalServerStartTask{
		SBaremetalTaskBase: newBaremetalTaskBase(userCred, baremetal, taskId, data),
	}
	task.SetVirtualObject(task)
	task.SetStage(task.DoBoot)
	return task
}

func (self *SBaremetalServerStartTask) DoBoot(ctx context.Context, args interface{}) error {
	if self.Baremetal.HasBMC() {
		// 直接使用ipmitool操作开关机，不通过redfish，原因redfish存在接口响应超时问题
		err := self.Baremetal.DoDiskBoot()
		if err != nil {
			return errors.Wrap(err, "DoDiskBoot")
		}
		// 原逻辑
		// conf := self.Baremetal.GetRawIPMIConfikg()
		// if !conf.CdromBoot {
		// 	// err := self.Baremetal.DoPXEBoot()
		// 	err := self.Baremetal.DoDiskBoot()
		// 	if err != nil {
		// 		return errors.Wrap(err, "DoDiskBoot")
		// 	}
		// } else {
		// 	err := self.Baremetal.DoRedfishPowerOn()
		// 	if err != nil {
		// 		return errors.Wrap(err, "DoRedfishPowerOn")
		// 	}
		// }
	} else {
		if err := self.Baremetal.SSHReboot(ctx); err != nil {
			return errors.Wrap(err, "Try reboot")
		}
	}
	self.SetStage(self.WaitForStart)
	ExecuteTask(self, nil)
	return nil
}

func (self *SBaremetalServerStartTask) GetName() string {
	return "BaremetalServerStartTask"
}

func (self *SBaremetalServerStartTask) WaitForStart(ctx context.Context, args interface{}) error {
	status, err := self.Baremetal.GetPowerStatus()
	if err != nil {
		return errors.Wrap(err, "Wait for start")
	}
	ip := self.Baremetal.GetAccessIp()

	log.Infof("%s WaitForStart status=%s, sshAccessIP=%s", self.GetName(), status, ip)
	if status == types.POWER_STATUS_ON {
		// ping IP,如果10分钟还没有ping通，默认设置为启动成功，采用ipmitool的电源设置状态
		for i := 0; i < 60; i++ {
			if ip != "" {
				// 用ping命令来判断是否启动成功
				cmd := exec.Command("ping", "-c", "1", ip)
				err := cmd.Run()
				if err == nil {
					log.Infof("BaremetalServerStartTask WaitForStart success, ping %s success", ip)
					// 延迟10S等待ssh启动
					time.Sleep(10 * time.Second)
					break
				}
				log.Infof("BaremetalServerStartTask WaitForStart, ping %s fail, has spend time %v S, err: %v ", ip, i*10, err.Error())
			}
			time.Sleep(10 * time.Second)
		}
		self.SetStage(self.OnStartComplete)
	}
	ExecuteTask(self, nil)
	return nil
}

func (self *SBaremetalServerStartTask) OnStartComplete(ctx context.Context, args interface{}) error {
	self.Baremetal.SyncAllStatus(ctx, types.POWER_STATUS_ON)
	SetTaskComplete(self, nil)
	return nil
}
