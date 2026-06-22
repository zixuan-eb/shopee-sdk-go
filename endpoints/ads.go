package endpoints

import (
	"context"
	"github.com/zixuan-eb/shopee-sdk-go/client"
	"github.com/zixuan-eb/shopee-sdk-go/models"
	"net/http"
)

type AdsApiService struct {
	client *client.APIClient
}

func NewAdsApiService(client *client.APIClient) *AdsApiService {
	return &AdsApiService{client: client}
}

// GetTotalBalance 获取广告余额
// Use this API to return the seller's Real-time total balance of their ads credit including the paid credits and free credits.
func (s *AdsApiService) GetTotalBalance(ctx context.Context) (*models.GetTotalBalanceResponse, *http.Response, error) {
	var result models.GetTotalBalanceResponse
	resp, err := s.client.Call(ctx, "/api/v2/ads/get_total_balance", http.MethodGet, nil, &result)
	return &result, resp, err
}

// GetCPCHourlyPerformance 获取店铺级 CPC 广告单日每小时表现
// Use this API to get Shop level CPC ads single-date hourly performance.
func (s *AdsApiService) GetCPCHourlyPerformance(ctx context.Context, req models.GetCPCHourlyPerformanceRequest) (*models.GetCPCHourlyPerformanceResponse, *http.Response, error) {
	var result models.GetCPCHourlyPerformanceResponse
	resp, err := s.client.Call(ctx, "/api/v2/ads/get_all_cpc_ads_hourly_performance", http.MethodGet, req, &result)
	return &result, resp, err
}

// GetCPCDailyPerformance 获取店铺级 CPC 广告多日每日表现
// Use this API to get Shop level CPC ads multiple-days daily performance.
func (s *AdsApiService) GetCPCDailyPerformance(ctx context.Context, req models.GetCPCDailyPerformanceRequest) (*models.GetCPCDailyPerformanceResponse, *http.Response, error) {
	var result models.GetCPCDailyPerformanceResponse
	resp, err := s.client.Call(ctx, "/api/v2/ads/get_all_cpc_ads_daily_performance", http.MethodGet, req, &result)
	return &result, resp, err
}

// GetProductCampaignDailyPerformance 获取 Product level ads multiple-days daily performance.
func (s *AdsApiService) GetProductCampaignDailyPerformance(ctx context.Context, req models.GetProductCampaignDailyPerformanceRequest) (*models.GetProductCampaignDailyPerformanceResponse, *http.Response, error) {
	var result models.GetProductCampaignDailyPerformanceResponse
	resp, err := s.client.Call(ctx, "/api/v2/ads/get_product_campaign_daily_performance", http.MethodGet, req, &result)
	return &result, resp, err
}

// GetProductCampaignHourlyPerformance 获取 Product level ads single-day hourly performance.
func (s *AdsApiService) GetProductCampaignHourlyPerformance(ctx context.Context, req models.GetProductCampaignHourlyPerformanceRequest) (*models.GetProductCampaignHourlyPerformanceResponse, *http.Response, error) {
	var result models.GetProductCampaignHourlyPerformanceResponse
	resp, err := s.client.Call(ctx, "/api/v2/ads/get_product_campaign_hourly_performance", http.MethodGet, req, &result)
	return &result, resp, err
}

// GetProductLevelCampaignIdList 获取 Product level campaign ID list
func (s *AdsApiService) GetProductLevelCampaignIdList(ctx context.Context, req models.GetProductLevelCampaignIdListRequest) (*models.GetProductLevelCampaignIdListResponse, *http.Response, error) {
	var result models.GetProductLevelCampaignIdListResponse
	resp, err := s.client.Call(ctx, "/api/v2/ads/get_product_level_campaign_id_list", http.MethodGet, req, &result)
	return &result, resp, err
}

// GetProductLevelCampaignSettingInfo 获取商品广告计划配置信息
func (s *AdsApiService) GetProductLevelCampaignSettingInfo(ctx context.Context, req models.GetProductLevelCampaignSettingInfoRequest) (*models.GetProductLevelCampaignSettingInfoResponse, *http.Response, error) {
	var result models.GetProductLevelCampaignSettingInfoResponse
	resp, err := s.client.Call(ctx, "/api/v2/ads/get_product_level_campaign_setting_info", http.MethodGet, req, &result)
	return &result, resp, err
}

// GetGmsCampaignPerformance 获取 GMS 广告计划汇总表现数据
// POST /api/v2/ads/get_gms_campaign_performance
func (s *AdsApiService) GetGmsCampaignPerformance(ctx context.Context, req models.GetGmsCampaignPerformanceRequest) (*models.GetGmsCampaignPerformanceResponse, *http.Response, error) {
	var result models.GetGmsCampaignPerformanceResponse
	resp, err := s.client.Call(ctx, "/api/v2/ads/get_gms_campaign_performance", http.MethodPost, req, &result)
	return &result, resp, err
}
