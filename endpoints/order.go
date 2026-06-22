package endpoints

import (
	"context"
	"github.com/zixuan-eb/shopee-sdk-go/client"
	"github.com/zixuan-eb/shopee-sdk-go/models"
	"net/http"
)

type OrderApiService struct {
	client *client.APIClient
}

func NewOrderApiService(client *client.APIClient) *OrderApiService {
	return &OrderApiService{
		client: client,
	}
}

// GetOrderList 获取订单列表
// docs: https://open.shopee.com/documents/v2/v2.order.get_order_list?module=94&type=1
func (s *OrderApiService) GetOrderList(ctx context.Context, req models.GetOrderListRequest) (*models.GetOrderListResponse, *http.Response, error) {
	var result models.GetOrderListResponse
	resp, err := s.client.Call(ctx, "/api/v2/order/get_order_list", http.MethodGet, req, &result)
	return &result, resp, err
}

// GetOrderDetail 获取订单详情 (批量，每次最多50个)
// docs: https://open.shopee.com/documents/v2/v2.order.get_order_detail?module=94&type=1
func (s *OrderApiService) GetOrderDetail(ctx context.Context, req models.GetOrderDetailRequest) (*models.GetOrderDetailResponse, *http.Response, error) {
	var result models.GetOrderDetailResponse
	resp, err := s.client.Call(ctx, "/api/v2/order/get_order_detail", http.MethodGet, req, &result)
	return &result, resp, err
}
