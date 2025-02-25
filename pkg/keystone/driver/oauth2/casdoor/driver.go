package casdoor

import (
	"context"
	"fmt"
	"yunion.io/x/jsonutils"
	api "yunion.io/x/onecloud/pkg/apis/identity"
	"yunion.io/x/onecloud/pkg/keystone/driver/oauth2"
	"yunion.io/x/onecloud/pkg/util/casdoor"
	"yunion.io/x/pkg/errors"
)

type SCasdoorOAuth2Driver struct {
	oauth2.SOAuth2BaseDriver
}

func NewSCasdoorOAuth2Driver(appId string, secret string) oauth2.IOAuth2Driver {
	drv := &SCasdoorOAuth2Driver{
		SOAuth2BaseDriver: oauth2.SOAuth2BaseDriver{
			AppId:  appId,
			Secret: secret,
		},
	}
	return drv
}

func (drv *SCasdoorOAuth2Driver) GetSsoRedirectUri(ctx context.Context, callbackUrl, state string) (string, error) {
	cfg := ctx.Value("config").(api.TConfigs)
	endpoint := casdoor.GetEndpoint(cfg)
	req := map[string]string{
		"client_id":     drv.AppId,
		"redirect_uri":  callbackUrl,
		"scope":         "auth_user", // profile
		"response_type": "code",
		"state":         state,
	}
	urlStr := fmt.Sprintf("%s%s?%s", endpoint, "/login/oauth/authorize", jsonutils.Marshal(req).QueryString())
	return urlStr, nil
}

func (drv *SCasdoorOAuth2Driver) Authenticate(ctx context.Context, code string) (map[string][]string, error) {
	cfg := ctx.Value("config").(api.TConfigs)
	cli, err := casdoor.NewDefaultCasDoorClient(drv.AppId, drv.Secret, cfg)
	if err != nil {
		return nil, errors.Wrap(err, "casdoor.NewDefaultAlipayClient")
	}
	resp, err := cli.GetOAuthToken(ctx, code)
	if err != nil {
		return nil, errors.Wrap(err, "casdoor.GetOAuthToken")
	}
	userInfo, err := cli.GetUserInfo(ctx, resp.AccessToken)
	if err != nil {
		return nil, errors.Wrap(err, "casdoor.GetUserInfo")
	}
	attrs := make(map[string][]string)
	for k, v := range userInfo {
		attrs[k] = []string{v}
	}
	attrs["user_name"] = []string{fmt.Sprintf("casdoor-%s-%s", userInfo["name"], userInfo["user_id"])}
	return attrs, nil
}
