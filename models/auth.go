package models

type GetAccessTokenRequest struct {
	Code          string `json:"code"`
	PartnerID     int    `json:"partner_id"`
	ShopID        int    `json:"shop_id,omitempty"`
	MainAccountID int    `json:"main_account_id,omitempty"`
}

type RefreshAccessTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
	PartnerID    int    `json:"partner_id"`
	ShopID       int    `json:"shop_id,omitempty"`
	MerchantID   int    `json:"merchant_id,omitempty"`
}

type AccessTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpireIn     int    `json:"expire_in"`
	RequestID    string `json:"request_id"`
	Error        string `json:"error"`
	Message      string `json:"message"`
}
