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

package models

import (
	"context"

	"yunion.io/x/cloudmux/pkg/cloudprovider"
	"yunion.io/x/jsonutils"
	"yunion.io/x/log"
	"yunion.io/x/onecloud/pkg/cloudcommon/db/taskman"
	"yunion.io/x/onecloud/pkg/cloudcommon/validators"
	"yunion.io/x/onecloud/pkg/util/stringutils2"
	"yunion.io/x/pkg/errors"
	"yunion.io/x/sqlchemy"

	api "yunion.io/x/onecloud/pkg/apis/compute"
	"yunion.io/x/onecloud/pkg/cloudcommon/db"
	"yunion.io/x/onecloud/pkg/httperrors"
	"yunion.io/x/onecloud/pkg/mcclient"
)

type SElasticipDnatManager struct {
	db.SVirtualResourceBaseManager
	db.SExternalizedResourceBaseManager
	SManagedResourceBaseManager
	SCloudregionResourceBaseManager
}

var ElasticipDnatManager *SElasticipDnatManager

func init() {
	ElasticipDnatManager = &SElasticipDnatManager{
		SVirtualResourceBaseManager: db.NewVirtualResourceBaseManager(
			SElasticipDnat{},
			"elasticip_dnat_tbl",
			"eip_dnat",
			"eip_dnats",
		),
	}
	ElasticipDnatManager.SetVirtualObject(ElasticipDnatManager)
	ElasticipDnatManager.TableSpec().AddIndex(true, "eip_id", "external_port")
}

type SElasticipDnat struct {
	db.SVirtualResourceBase
	db.SExternalizedResourceBase

	SManagedResourceBase
	SCloudregionResourceBase `width:"36" charset:"ascii" nullable:"false" list:"user" create:"optional"`

	EipId        string `width:"36" charset:"ascii" list:"user" create:"required"`
	ExternalIP   string `width:"17" charset:"ascii" list:"user" create:"optional"`
	ExternalPort int    `list:"user" create:"required"`

	VpcId        string `width:"36" charset:"ascii" list:"user" create:"required"`
	Vpc          string `width:"36" charset:"ascii" list:"user" create:"optional"`
	ServerId     string `width:"36" charset:"ascii" list:"user" create:"optional"`
	InternalIP   string `width:"17" charset:"ascii" list:"user" create:"optional"`
	InternalPort int    `list:"user" create:"required"`
	IpProtocol   string `width:"8" charset:"ascii" list:"user" create:"required"`
}

func (self *SElasticipDnat) PostCreate(ctx context.Context, userCred mcclient.TokenCredential, ownerId mcclient.IIdentityProvider, query jsonutils.JSONObject, data jsonutils.JSONObject) {
	log.Infof("SElasticipDnat PostCreate")
	self.StartEipDnatCreateTask(ctx, userCred, "")
}

func (self *SElasticipDnat) StartEipDnatCreateTask(ctx context.Context, userCred mcclient.TokenCredential, parentTaskId string) error {
	log.Infof("SElasticipDnat StartEipDnatCreateTask")
	params := jsonutils.NewDict()
	task, err := taskman.TaskManager.NewTask(ctx, "EipDnatCreateTask", self, userCred, params, parentTaskId, "", nil)
	if err != nil {
		return errors.Wrap(err, "NewTask")
	}
	self.SetStatus(ctx, userCred, api.EIP_DNAT_STATUS_CREATING, "")
	return task.ScheduleRun(nil)
}

func (self *SElasticipDnat) ValidateDeleteCondition(ctx context.Context, info *api.ElasticipDnatDetails) error {
	log.Infof("SElasticipDnat ValidateDeleteCondition")
	return self.SVirtualResourceBase.ValidateDeleteCondition(ctx, nil)
}

func (self *SElasticipDnat) Delete(ctx context.Context, userCred mcclient.TokenCredential) error {
	log.Infof("SElasticipDnat Delete")
	self.SetStatus(ctx, userCred, api.EIP_DNAT_STATUS_DELETING, "")
	return nil
}

func (self *SElasticipDnat) CustomizeDelete(ctx context.Context, userCred mcclient.TokenCredential, query jsonutils.JSONObject, data jsonutils.JSONObject) error {
	log.Infof("SElasticipDnat CustomizeDelete")
	return self.StartEipDnatDeleteTask(ctx, userCred)
}

func (self *SElasticipDnat) RealDelete(ctx context.Context, userCred mcclient.TokenCredential) error {
	log.Infof("SElasticipDnat RealDelete")
	db.OpsLog.LogEvent(self, db.ACT_DELOCATE, self.GetShortDesc(ctx), userCred)
	self.SetStatus(ctx, userCred, api.EIP_DNAT_STATUS_DELETED, "real delete")
	if err := self.SVirtualResourceBase.Delete(ctx, userCred); err != nil {
		return err
	}
	return nil
}

func (self *SElasticipDnat) StartEipDnatDeleteTask(ctx context.Context, userCred mcclient.TokenCredential) error {
	log.Infof("SElasticipDnat StartEipDnatDeleteTask")
	task, err := taskman.TaskManager.NewTask(ctx, "EipDnatDeleteTask", self, userCred, nil, "", "", nil)
	if err != nil {
		log.Errorf("Start EipDnatDeleteTask fail %s", err)
		return err
	}
	task.ScheduleRun(nil)
	return nil
}

func (self *SElasticipDnat) ValidateUpdateData(ctx context.Context, userCred mcclient.TokenCredential, query jsonutils.JSONObject, input api.EipDnatUpdateInput) (api.EipDnatUpdateInput, error) {
	log.Infof("SElasticipDnat ValidateUpdateData")
	if input.VpcId == api.DEFAULT_VPC_ID {
		return input, httperrors.NewForbiddenError("Not support for default vpc")
	}
	_vpc, err := validators.ValidateModel(ctx, userCred, VpcManager, &input.VpcId)
	if err != nil {
		return input, err
	}
	vpc := _vpc.(*SVpc)
	if vpc.Status != api.VPC_STATUS_AVAILABLE {
		return input, httperrors.NewInvalidStatusError("VPC not ready")
	}
	if _, err = self.SVirtualResourceBase.ValidateUpdateData(ctx, userCred, query, input.VirtualResourceBaseUpdateInput); err != nil {
		return input, errors.Wrap(err, "SVirtualResourceBase.ValidateUpdateData")
	}
	return input, nil
}

func (self *SElasticipDnat) PreUpdate(ctx context.Context, userCred mcclient.TokenCredential, query jsonutils.JSONObject, data jsonutils.JSONObject) {
	log.Infof("SElasticipDnat PreUpdate")
	return
}

func (self *SElasticipDnat) PostUpdate(ctx context.Context, userCred mcclient.TokenCredential, query jsonutils.JSONObject, data jsonutils.JSONObject) {
	log.Infof("SElasticipDnat PostUpdate")
	self.SVirtualResourceBase.PostUpdate(ctx, userCred, query, data)

	input := api.EipDnatUpdateInput{}
	data.Unmarshal(&input)

	_, err := db.UpdateWithLock(ctx, self, func() error {
		self.VpcId = input.VpcId
		self.InternalIP = input.InternalIP
		self.InternalPort = input.InternalPort
		return nil
	})
	if err != nil {
		log.Errorf("unable to update eip dnat db")
	}

	return
}

func (self *SElasticipDnat) GetRegion() (*SCloudregion, error) {
	region, err := CloudregionManager.FetchById(self.CloudregionId)
	if err != nil {
		return nil, errors.Wrap(err, "CloudregionManager.FetchById")
	}
	return region.(*SCloudregion), nil
}

func (self *SElasticipDnat) GetIRegion(ctx context.Context) (cloudprovider.ICloudRegion, error) {
	region, err := self.GetRegion()
	if err != nil {
		return nil, errors.Wrap(err, "GetRegion")
	}
	provider, err := self.GetDriver(ctx)
	if err != nil {
		return nil, err
	}
	return provider.GetIRegionById(region.GetExternalId())
}

func (self *SElasticipDnat) GetEip() (*SElasticip, error) {
	q := ElasticipManager.Query().Equals("id", self.EipId)
	eips := []SElasticip{}
	err := db.FetchModelObjects(ElasticipManager, q, &eips)
	if err != nil {
		return nil, errors.Wrapf(err, "db.FetchModelObjects")
	}
	if len(eips) == 1 {
		return &eips[0], nil
	}
	if len(eips) == 0 {
		return nil, errors.Wrapf(cloudprovider.ErrNotFound, self.EipId)
	}
	return nil, errors.Wrapf(cloudprovider.ErrDuplicateId, self.EipId)
}

func (self *SElasticipDnat) GetServer() (*SGuest, error) {
	q := GuestManager.Query().Equals("id", self.ServerId)
	server := []SGuest{}
	err := db.FetchModelObjects(GuestManager, q, &server)
	if err != nil {
		return nil, errors.Wrapf(err, "db.FetchModelObjects")
	}
	if len(server) == 1 {
		return &server[0], nil
	}
	if len(server) == 0 {
		return nil, errors.Wrapf(cloudprovider.ErrNotFound, self.ServerId)
	}
	return nil, errors.Wrapf(cloudprovider.ErrDuplicateId, self.ServerId)
}

func (manager *SElasticipDnatManager) ValidateCreateData(ctx context.Context, userCred mcclient.TokenCredential, ownerId mcclient.IIdentityProvider, query jsonutils.JSONObject, input *api.ElasticipDnatCreateInput) (*api.ElasticipDnatCreateInput, error) {
	log.Infof("SElasticipDnat ValidateCreateData")
	if input.VpcId == api.DEFAULT_VPC_ID {
		return nil, httperrors.NewForbiddenError("Not support for default vpc")
	}
	_vpc, err := validators.ValidateModel(ctx, userCred, VpcManager, &input.VpcId)
	if err != nil {
		return nil, err
	}
	vpc := _vpc.(*SVpc)
	if vpc.Status != api.VPC_STATUS_AVAILABLE {
		return input, httperrors.NewInvalidStatusError("VPC not ready")
	}
	_eip, err := validators.ValidateModel(ctx, userCred, ElasticipManager, &input.EipId)
	if err != nil {
		return nil, err
	}
	eip := _eip.(*SElasticip)
	if eip.Status != api.EIP_STATUS_READY {
		return input, httperrors.NewInvalidStatusError("EIP not ready")
	}
	if len(eip.AssociateType) > 0 {
		return nil, httperrors.NewInvalidStatusError("eip %s alread associated", eip.Name)
	}
	if input.ServerId != "" {
		_server, err := validators.ValidateModel(ctx, userCred, GuestManager, &input.ServerId)
		if err != nil {
			return nil, err
		}
		server := _server.(*SGuest)
		if len(server.GetPrivateIPs()) == 0 {
			return nil, httperrors.NewInvalidStatusError("server %s not ready", input.ServerId)
		}
	}

	q := manager.Query().SubQuery()
	count, err := q.Query().Filter(sqlchemy.Equals(q.Field("eip_id"), input.EipId)).
		Filter(sqlchemy.Equals(q.Field("external_port"), input.ExternalPort)).CountWithError()
	if err != nil {
		return input, httperrors.NewInternalServerError("checkout eip port uniqueness fail %s", err)
	}
	if count > 0 {
		return input, httperrors.NewDuplicateResourceError("eip %s port %d has been occupied", input.EipId, input.ExternalPort)
	}

	return input, nil
}

func (manager *SElasticipDnatManager) ListItemFilter(ctx context.Context, q *sqlchemy.SQuery, userCred mcclient.TokenCredential, query api.ElasticipDnatListInput) (*sqlchemy.SQuery, error) {
	var err error

	q, err = manager.SVirtualResourceBaseManager.ListItemFilter(ctx, q, userCred, query.VirtualResourceListInput)
	if err != nil {
		return nil, errors.Wrap(err, "SVirtualResourceBaseManager.ListItemFilter")
	}
	q, err = manager.SManagedResourceBaseManager.ListItemFilter(ctx, q, userCred, query.ManagedResourceListInput)
	if err != nil {
		return nil, errors.Wrap(err, "SManagedResourceBaseManager.ListItemFilter")
	}

	if len(query.EipId) > 0 {
		q = q.In("eip_id", query.EipId)
	}

	if query.ExternalPort > 0 {
		q = q.In("external_port", query.ExternalPort)
	}

	if len(query.VpcId) > 0 {
		q = q.In("vpc_id", query.VpcId)
	}

	if len(query.ServerId) > 0 {
		q = q.In("server_id", query.ServerId)
	}

	return q, nil
}

func (manager *SElasticipDnatManager) OrderByExtraFields(ctx context.Context, q *sqlchemy.SQuery, userCred mcclient.TokenCredential, query api.ElasticipDnatListInput) (*sqlchemy.SQuery, error) {
	var err error
	q, err = manager.SVirtualResourceBaseManager.OrderByExtraFields(ctx, q, userCred, query.VirtualResourceListInput)
	if err != nil {
		return nil, errors.Wrap(err, "SVirtualResourceBaseManager.OrderByExtraFields")
	}
	q, err = manager.SManagedResourceBaseManager.OrderByExtraFields(ctx, q, userCred, query.ManagedResourceListInput)
	if err != nil {
		return nil, errors.Wrap(err, "SManagedResourceBaseManager.OrderByExtraFields")
	}
	return q, nil
}

func (manager *SElasticipDnatManager) QueryDistinctExtraField(q *sqlchemy.SQuery, field string) (*sqlchemy.SQuery, error) {
	var err error
	q, err = manager.SVirtualResourceBaseManager.QueryDistinctExtraField(q, field)
	if err == nil {
		return q, nil
	}
	q, err = manager.SManagedResourceBaseManager.QueryDistinctExtraField(q, field)
	if err == nil {
		return q, nil
	}
	q, err = manager.SCloudregionResourceBaseManager.QueryDistinctExtraField(q, field)
	if err == nil {
		return q, nil
	}
	return q, httperrors.ErrNotFound
}

func (manager *SElasticipDnatManager) ListItemExportKeys(ctx context.Context, q *sqlchemy.SQuery, userCred mcclient.TokenCredential, keys stringutils2.SSortedStrings) (*sqlchemy.SQuery, error) {
	var err error

	q, err = manager.SVirtualResourceBaseManager.ListItemExportKeys(ctx, q, userCred, keys)
	if err != nil {
		return nil, errors.Wrap(err, "SVirtualResourceBaseManager.ListItemExportKeys")
	}

	if keys.ContainsAny(manager.SManagedResourceBaseManager.GetExportKeys()...) {
		q, err = manager.SManagedResourceBaseManager.ListItemExportKeys(ctx, q, userCred, keys)
		if err != nil {
			return nil, errors.Wrap(err, "SManagedResourceBaseManager.ListItemExportKeys")
		}
	}

	return q, nil
}

func (manager *SElasticipDnatManager) FetchCustomizeColumns(ctx context.Context, userCred mcclient.TokenCredential, query jsonutils.JSONObject, objs []interface{}, fields stringutils2.SSortedStrings, isList bool) []api.ElasticipDnatDetails {
	rows := make([]api.ElasticipDnatDetails, len(objs))
	virtRows := manager.SVirtualResourceBaseManager.FetchCustomizeColumns(ctx, userCred, query, objs, fields, isList)
	managerRows := manager.SManagedResourceBaseManager.FetchCustomizeColumns(ctx, userCred, query, objs, fields, isList)
	regionRows := manager.SCloudregionResourceBaseManager.FetchCustomizeColumns(ctx, userCred, query, objs, fields, isList)
	for i := range rows {
		rows[i] = api.ElasticipDnatDetails{
			VirtualResourceDetails:  virtRows[i],
			ManagedResourceInfo:     managerRows[i],
			CloudregionResourceInfo: regionRows[i],
		}
	}
	return rows
}
