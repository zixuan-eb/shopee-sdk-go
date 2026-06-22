package sdk

import (
	"github.com/zixuan-eb/shopee-sdk-go/client"
	"github.com/zixuan-eb/shopee-sdk-go/config"
	"github.com/zixuan-eb/shopee-sdk-go/endpoints"
	"strconv"
)

type ShopeeSDK struct {
	Client  *client.APIClient
	Auth    *endpoints.AuthApiService
	Shop    *endpoints.ShopApiService
	Order   *endpoints.OrderApiService
	Product *endpoints.ProductApiService
	Ads     *endpoints.AdsApiService
}

func New(cfg *config.Configuration) *ShopeeSDK {
	apiClient := client.NewAPIClient(cfg)
	return &ShopeeSDK{
		Client:  apiClient,
		Auth:    endpoints.NewAuthApiService(apiClient),
		Shop:    endpoints.NewShopApiService(apiClient),
		Order:   endpoints.NewOrderApiService(apiClient),
		Product: endpoints.NewProductApiService(apiClient),
		Ads:     endpoints.NewAdsApiService(apiClient),
	}
}

func Default(partnerID int64, partnerKey string) *ShopeeSDK {
	cfg := config.NewConfiguration()
	cfg.PartnerID = strconv.FormatInt(partnerID, 10)
	cfg.PartnerKey = partnerKey
	cfg.IsSandbox = false
	return New(cfg)
}

func Sandbox(partnerID int64, partnerKey string) *ShopeeSDK {
	cfg := config.NewConfiguration()
	cfg.PartnerID = strconv.FormatInt(partnerID, 10)
	cfg.PartnerKey = partnerKey
	cfg.IsSandbox = true
	return New(cfg)
}
