package compute

import (
	"fmt"
	"testing"
	"yunion.io/x/jsonutils"
)

func TestAppendMetricTags(t *testing.T) {

	tests := []struct {
		name string
		args GuestJsonDesc
	}{
		// TODO: Add test cases.
		{
			name: "test1",
			args: GuestJsonDesc{
				Name:            "control01",
				Hostname:        "",
				Description:     "",
				UUID:            "65f43b1e-0a35-486c-8997-3f9c3be84f09",
				Mem:             524288,
				CpuSockets:      0,
				Cpu:             112,
				Vga:             "",
				Vdi:             "",
				Machine:         "",
				Bios:            "",
				BootOrder:       "",
				SrcIpCheck:      false,
				SrcMacCheck:     false,
				IsMaster:        (*bool)(nil),
				IsSlave:         (*bool)(nil),
				IsVolatileHost:  false,
				HostId:          "",
				IsolatedDevices: []*IsolatedDeviceJsonDesc(nil),
				CpuNumaPin:      []SCpuNumaPin(nil),
				Domain:          "cloud.onecloud.io",
				//Nics:               []*GuestnetworkJsonDesc{(*GuestnetworkJsonDesc)(0xc002a89440)},
				Disks:              []*GuestdiskJsonDesc(nil),
				Cdrom:              (*GuestcdromJsonDesc)(nil),
				Cdroms:             []*GuestcdromJsonDesc(nil),
				Floppys:            []*GuestfloppyJsonDesc(nil),
				Tenant:             "system",
				TenantId:           "1430304ba81a443d8e04998e484eb624",
				DomainId:           "default",
				ProjectDomain:      "Default",
				Keypair:            "",
				Pubkey:             "",
				NetworkRoles:       []string(nil),
				Secgroups:          []*SecgroupJsonDesc(nil),
				SecurityRules:      "",
				AdminSecurityRules: "",
				ExtraOptions:       jsonutils.JSONObject(nil),
				Kvm:                "",
				Zone:               "zone0",
				ZoneId:             "a05d4a4c-0e59-4b4d-81a9-c292845fae8c",
				OsName:             "Linux",
				Metadata: map[string]string{
					"__monitor_agent":          "true",
					"__ssh_port":               "22",
					"host_ip":                  "10.122.1.2",
					"is_fake_baremetal_server": "true",
					"user:auth":                "cm9vdDplOHVCTU5tOXl1MUtSeCts",
					"user:order_id":            "240",
					"user:server_status":       "success",
					"user:sub_order_id":        "465",
					"user:template_id":         "4c2d362a-c5a1-4d4d-817f-5145a8601701",
					"user:user_id":             "1",
				},
				UserData:       "",
				PendingDeleted: false,
				ScalingGroupId: "",
				DiskConfig:     (*jsonutils.JSONArray)(nil),
				//DiskConfig:     (*jsonutils.JSONArray)(nil),
				//NicsStandby: []*GuestnetworkJsonDesc{
				//	(*GuestnetworkJsonDesc)(0xc0033ce900),
				//	(*GuestnetworkJsonDesc)(0xc003760480),
				//	(*GuestnetworkJsonDesc)(0xc0038926c0),
				//	(*GuestnetworkJsonDesc)(0xc0039aa480),
				//},
				InstanceSnapshotInfo: struct {
					InstanceSnapshotId string `json:"instance_snapshot_id"`
					InstanceId         string `json:"instance_id"`
				}{
					InstanceSnapshotId: "",
					InstanceId:         "",
				},
				EncryptKeyId: "",
				IsDaemon:     false,
				LightMode:    false,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			descJson := jsonutils.Marshal(tt.args)
			fmt.Println(descJson.Get("name"))
			fmt.Println(descJson.String())
			fmt.Println(tt.name)
		})
	}
}
