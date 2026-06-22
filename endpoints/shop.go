package endpoints

import (
	"context"
	"github.com/zixuan-eb/shopee-sdk-go/client"
	"github.com/zixuan-eb/shopee-sdk-go/models"
	"net/http"
)

type ShopApiService struct {
	client *client.APIClient
}

func NewShopApiService(client *client.APIClient) *ShopApiService {
	return &ShopApiService{client: client}
}

func (s *ShopApiService) GetShopInfo(ctx context.Context) (*models.GetShopInfoResponse, *http.Response, error) {
	var result models.GetShopInfoResponse
	resp, err := s.client.Call(ctx, "/api/v2/shop/get_shop_info", http.MethodGet, nil, &result)
	return &result, resp, err
}
