package casdoor

import (
	api "yunion.io/x/onecloud/pkg/apis/identity"
	"yunion.io/x/onecloud/pkg/keystone/driver/oauth2"
)

type SCasdoorDriverFactory struct{}

func (drv SCasdoorDriverFactory) NewDriver(appId string, secret string) oauth2.IOAuth2Driver {
	return NewSCasdoorOAuth2Driver(appId, secret)
}

func (drv SCasdoorDriverFactory) TemplateName() string {
	return api.IdpTemplateCasdoor
}

func (drv SCasdoorDriverFactory) IdpAttributeOptions() api.SIdpAttributeOptions {
	return api.SIdpAttributeOptions{
		UserNameAttribute:        "user_name",
		UserIdAttribute:          "user_id",
		UserDisplaynameAttribtue: "nick_name",
		ProjectAttribute:         "org",
	}
}

func (drv SCasdoorDriverFactory) ValidateConfig(conf api.SOAuth2IdpConfigOptions) error {
	return nil
}

func init() {
	oauth2.Register(&SCasdoorDriverFactory{})
}
