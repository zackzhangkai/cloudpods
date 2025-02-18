package casdoor

import (
	"context"
	"github.com/casdoor/casdoor-go-sdk/casdoorsdk"
	"golang.org/x/oauth2"
	api "yunion.io/x/onecloud/pkg/apis/identity"
)

type Client struct {
	*casdoorsdk.Client
}

func (c *Client) GetUserInfo(ctx context.Context, token string) (map[string]string, error) {
	info, err := c.Client.ParseJwtToken(token)
	if err != nil {
		return nil, err
	}
	return map[string]string{
		"name":      info.Name,
		"user_id":   info.Id,
		"nick_name": info.DisplayName,
		"email":     info.Email,
		"phone":     info.Phone,
		"org":       info.Owner,
	}, err
}

func (c *Client) GetOAuthToken(ctx context.Context, code string) (*oauth2.Token, error) {
	return c.Client.GetOAuthToken(code, "")
}

func GetEndpoint(cfg api.TConfigs) string {
	ac := cfg["oauth2"]
	endpoint := ""
	if val, ok := ac["url"]; ok {
		if vv, err := val.GetString(); err == nil {
			endpoint = vv
		}
	}
	return endpoint
}

func GetCertificate(cfg api.TConfigs) string {
	ac := cfg["oauth2"]
	certificate := ""
	if val, ok := ac["certificate"]; ok {
		if vv, err := val.GetString(); err == nil {
			certificate = vv
		}
	}
	return certificate
}

func NewDefaultCasDoorClient(id, secret string, cfg api.TConfigs) (*Client, error) {
	endpoint := GetEndpoint(cfg)
	certificate := GetCertificate(cfg)
	c := casdoorsdk.NewClientWithConf(&casdoorsdk.AuthConfig{
		Endpoint:     endpoint,
		ClientId:     id,
		ClientSecret: secret,
		Certificate:  certificate,
	})
	return &Client{
		c,
	}, nil
}
