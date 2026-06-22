package endpoints

import (
	"context"
	"github.com/zixuan-eb/shopee-sdk-go/client"
	"github.com/zixuan-eb/shopee-sdk-go/models"
	"net/http"
)

type AuthApiService struct {
	client *client.APIClient
}

func NewAuthApiService(client *client.APIClient) *AuthApiService {
	return &AuthApiService{client: client}
}

func (s *AuthApiService) GetAccessToken(ctx context.Context, req models.GetAccessTokenRequest) (*models.AccessTokenResponse, *http.Response, error) {
	var result models.AccessTokenResponse
	resp, err := s.client.Call(ctx, "/api/v2/auth/token/get", http.MethodPost, req, &result)
	return &result, resp, err
}

func (s *AuthApiService) RefreshAccessToken(ctx context.Context, req models.RefreshAccessTokenRequest) (*models.AccessTokenResponse, *http.Response, error) {
	var result models.AccessTokenResponse
	resp, err := s.client.Call(ctx, "/api/v2/auth/access_token/get", http.MethodPost, req, &result)
	return &result, resp, err
}
