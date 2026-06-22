package config

import (
	"context"
	"log"
	"net/http"
	"os"
)

type contextKey string

const (
	ContextAccessToken contextKey = "accessToken"
	ContextShopID      contextKey = "shopId"

	BaseURL        = "https://openplatform.shopee.cn"
	BaseURLSandbox = "https://openplatform.sandbox.test-stable.shopee.cn"
)

type Configuration struct {
	PartnerID  string
	PartnerKey string
	BaseURL    string
	IsSandbox  bool
	UserAgent  string
	HTTPClient *http.Client

	// 代理与日志
	EnableProxy bool
	ProxyUrl    string
	EnableLog   bool
	Logger      *log.Logger // API 请求响应 Logger
}

func NewConfiguration() *Configuration {
	return &Configuration{
		PartnerID:  os.Getenv("SHOPEE_PARTNER_ID"),
		PartnerKey: os.Getenv("SHOPEE_PARTNER_KEY"),
		BaseURL:    BaseURL,
		IsSandbox:  false,
		UserAgent:  "Shopee-Go-SDK/1.0.0",
		HTTPClient: http.DefaultClient,
	}
}

func (c *Configuration) GetContextAccessToken(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(ContextAccessToken); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func (c *Configuration) GetContextShopID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(ContextShopID); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
