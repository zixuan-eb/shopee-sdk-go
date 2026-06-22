package models

// ========== GetOrderList ==========

type GetOrderListRequest struct {
	TimeRangeField            string `json:"time_range_field"`
	TimeFrom                  int64  `json:"time_from"`
	TimeTo                    int64  `json:"time_to"`
	PageSize                  int    `json:"page_size"`
	Cursor                    string `json:"cursor,omitempty"`
	OrderStatus               string `json:"order_status,omitempty"`
	ResponseOptionalFields    string `json:"response_optional_fields,omitempty"`
	RequestOrderStatusPending bool   `json:"request_order_status_pending,omitempty"`
}

type OrderBrief struct {
	OrderSN     string `json:"order_sn"`
	OrderStatus string `json:"order_status"`
	BookingSN   string `json:"booking_sn"`
}

type GetOrderListResponse struct {
	CommonResponse
	Response struct {
		More       bool         `json:"more"`
		NextCursor string       `json:"next_cursor"`
		OrderList  []OrderBrief `json:"order_list"`
	} `json:"response"`
}

// ========== GetOrderDetail ==========

type GetOrderDetailRequest struct {
	OrderSnList               string `json:"order_sn_list"`
	ResponseOptionalFields    string `json:"response_optional_fields,omitempty"`
	RequestOrderStatusPending bool   `json:"request_order_status_pending,omitempty"`
}

// OrderDetailItem 订单内的商品信息
type OrderDetailItem struct {
	ItemID                 int64   `json:"item_id"`
	ItemName               string  `json:"item_name"`
	ItemSku                string  `json:"item_sku"`
	ModelID                int64   `json:"model_id"`
	ModelName              string  `json:"model_name"`
	ModelSku               string  `json:"model_sku"`
	ModelQuantityPurchased int32   `json:"model_quantity_purchased"`
	ModelOriginalPrice     float64 `json:"model_original_price"`
	ModelDiscountedPrice   float64 `json:"model_discounted_price"`
	PromotionType          string  `json:"promotion_type"`
	PromotionID            int64   `json:"promotion_id"`
	OrderItemID            int64   `json:"order_item_id"`
	ImageInfo              struct {
		ImageURL string `json:"image_url"`
	} `json:"image_info"`
	Weight    float64 `json:"weight"`
	Wholesale bool    `json:"wholesale"`
}

// OrderDetail 订单详情
type OrderDetail struct {
	OrderSN              string  `json:"order_sn"`
	Region               string  `json:"region"`
	Currency             string  `json:"currency"`
	COD                  bool    `json:"cod"`
	TotalAmount          float64 `json:"total_amount"`
	OrderStatus          string  `json:"order_status"`
	ShippingCarrier      string  `json:"shipping_carrier"`
	PaymentMethod        string  `json:"payment_method"`
	EstimatedShippingFee float64 `json:"estimated_shipping_fee"`
	ActualShippingFee    float64 `json:"actual_shipping_fee"`
	MessageToSeller      string  `json:"message_to_seller"`
	CreateTime           int64   `json:"create_time"`
	UpdateTime           int64   `json:"update_time"`
	DaysToShip           int32   `json:"days_to_ship"`
	ShipByDate           int64   `json:"ship_by_date"`
	PayTime              int64   `json:"pay_time"`
	BuyerUserID          int64   `json:"buyer_user_id"`
	BuyerUsername        string  `json:"buyer_username"`
	Note                 string  `json:"note"`
	CancelBy             string  `json:"cancel_by"`
	CancelReason         string  `json:"cancel_reason"`
	BuyerCancelReason    string  `json:"buyer_cancel_reason"`
	FulfillmentFlag      string  `json:"fulfillment_flag"`
	SplitUp              bool    `json:"split_up"`
	BookingSN            string  `json:"booking_sn"`
	RecipientAddress     struct {
		Name        string `json:"name"`
		Phone       string `json:"phone"`
		Town        string `json:"town"`
		District    string `json:"district"`
		City        string `json:"city"`
		State       string `json:"state"`
		Region      string `json:"region"`
		Zipcode     string `json:"zipcode"`
		FullAddress string `json:"full_address"`
	} `json:"recipient_address"`
	ItemList    []OrderDetailItem `json:"item_list"`
	PackageList []struct {
		PackageNumber   string `json:"package_number"`
		LogisticsStatus string `json:"logistics_status"`
		ShippingCarrier string `json:"shipping_carrier"`
	} `json:"package_list"`
}

type GetOrderDetailResponse struct {
	CommonResponse
	Response struct {
		OrderList []OrderDetail `json:"order_list"`
	} `json:"response"`
}
