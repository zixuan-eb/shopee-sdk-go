package endpoints

import (
	"context"
	"github.com/zixuan-eb/shopee-sdk-go/client"
	"github.com/zixuan-eb/shopee-sdk-go/models"
	"net/http"
)

type ProductApiService struct {
	client *client.APIClient
}

func NewProductApiService(client *client.APIClient) *ProductApiService {
	return &ProductApiService{client: client}
}

func (s *ProductApiService) GetItemList(ctx context.Context, req models.GetItemListRequest) (*models.GetItemListResponse, *http.Response, error) {
	var result models.GetItemListResponse
	resp, err := s.client.Call(ctx, "/api/v2/product/get_item_list", http.MethodGet, req, &result)
	return &result, resp, err
}

func (s *ProductApiService) GetItemBaseInfo(ctx context.Context, req models.GetItemBaseInfoRequest) (*models.GetItemBaseInfoResponse, *http.Response, error) {
	var result models.GetItemBaseInfoResponse
	resp, err := s.client.Call(ctx, "/api/v2/product/get_item_base_info", http.MethodGet, req, &result)
	return &result, resp, err
}

func (s *ProductApiService) GetItemExtraInfo(ctx context.Context, req models.GetItemExtraInfoRequest) (*models.GetItemExtraInfoResponse, *http.Response, error) {
	var result models.GetItemExtraInfoResponse
	resp, err := s.client.Call(ctx, "/api/v2/product/get_item_extra_info", http.MethodGet, req, &result)
	return &result, resp, err
}

func (s *ProductApiService) GetModelList(ctx context.Context, req models.GetModelListRequest) (*models.GetModelListResponse, *http.Response, error) {
	var result models.GetModelListResponse
	resp, err := s.client.Call(ctx, "/api/v2/product/get_model_list", http.MethodGet, req, &result)
	return &result, resp, err
}
