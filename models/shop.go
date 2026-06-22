package models

type ShopInfo struct {
	ShopName            string `json:"shop_name"`
	Region              string `json:"region"`
	Status              string `json:"status"`
	AuthTime            int64  `json:"auth_time"`
	ExpireTime          int64  `json:"expire_time"`
	IsCB                bool   `json:"is_cb"`
	IsSip               bool   `json:"is_sip"`
	MerchantID          int64  `json:"merchant_id"`
	ShopFulfillmentFlag string `json:"shop_fulfillment_flag"`
}

type GetShopInfoResponse struct {
	CommonResponse
	ShopName            string   `json:"shop_name"`
	Region              string   `json:"region"`
	Status              string   `json:"status"`
	AuthTime            int64    `json:"auth_time"`
	ExpireTime          int64    `json:"expire_time"`
	IsCB                bool     `json:"is_cb"`
	IsSip               bool     `json:"is_sip"`
	MerchantID          *int64   `json:"merchant_id"`
	ShopFulfillmentFlag string   `json:"shop_fulfillment_flag"`
	Response            ShopInfo `json:"response"` // 兼容部分环境的嵌套格式
}
