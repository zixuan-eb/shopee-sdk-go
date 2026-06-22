package models

// ========== GetTotalBalance ==========

type GetTotalBalanceResponse struct {
	CommonResponse
	Response struct {
		DataTimestamp int64   `json:"data_timestamp"`
		TotalBalance  float64 `json:"total_balance"`
	} `json:"response"`
}

// ========== CPC Performance Common ==========

type CPCPerformance struct {
	Hour              int32   `json:"hour,omitempty"`
	Date              string  `json:"date"`
	Impression        int32   `json:"impression"`
	Clicks            int32   `json:"clicks"`
	Ctr               float64 `json:"ctr"`
	DirectOrder       int32   `json:"direct_order"`
	BroadOrder        int32   `json:"broad_order"`
	DirectConversions float64 `json:"direct_conversions"`
	BroadConversions  float64 `json:"broad_conversions"`
	DirectItemSold    int32   `json:"direct_item_sold"`
	BroadItemSold     int32   `json:"broad_item_sold"`
	DirectGmv         float64 `json:"direct_gmv"`
	BroadGmv          float64 `json:"broad_gmv"`
	Expense           float64 `json:"expense"`
	CostPerConversion float64 `json:"cost_per_conversion"`
	DirectRoas        float64 `json:"direct_roas"`
	BroadRoas         float64 `json:"broad_roas"`
}

// ========== GetCPCHourlyPerformance ==========

type GetCPCHourlyPerformanceRequest struct {
	PerformanceDate string `json:"performance_date"` // DD-MM-YYYY
}

type GetCPCHourlyPerformanceResponse struct {
	CommonResponse
	Response []CPCPerformance `json:"response"`
}

// ========== GetCPCDailyPerformance ==========

type GetCPCDailyPerformanceRequest struct {
	StartDate string `json:"start_date"` // DD-MM-YYYY
	EndDate   string `json:"end_date"`   // DD-MM-YYYY
}

type GetCPCDailyPerformanceResponse struct {
	CommonResponse
	Response []CPCPerformance `json:"response"`
}

// ========== Product Campaign Performance ==========

type ProductCampaignMetrics struct {
	Hour              int32   `json:"hour,omitempty"`
	Date              string  `json:"date"`
	Impression        int64   `json:"impression"`
	Clicks            int64   `json:"clicks"`
	Ctr               float64 `json:"ctr"`
	Expense           float64 `json:"expense"`
	BroadGmv          float64 `json:"broad_gmv"`
	BroadOrder        int64   `json:"broad_order"`
	BroadOrderAmount  int64   `json:"broad_order_amount"`
	BroadRoi          float64 `json:"broad_roi"`
	BroadCir          float64 `json:"broad_cir"`
	Cr                float64 `json:"cr"`
	Cpc               float64 `json:"cpc"`
	DirectOrder       int64   `json:"direct_order"`
	DirectOrderAmount int64   `json:"direct_order_amount"`
	DirectGmv         float64 `json:"direct_gmv"`
	DirectRoi         float64 `json:"direct_roi"`
	DirectCir         float64 `json:"direct_cir"`
	DirectCr          float64 `json:"direct_cr"`
	Cpdc              float64 `json:"cpdc"`
}

type ProductCampaign struct {
	CampaignId        int64                    `json:"campaign_id"`
	AdType            string                   `json:"ad_type"`
	CampaignPlacement string                   `json:"campaign_placement"`
	AdName            string                   `json:"ad_name"`
	MetricsList       []ProductCampaignMetrics `json:"metrics_list"`
}

type ProductCampaignPerformance struct {
	ShopId       int64             `json:"shop_id"`
	Region       string            `json:"region"`
	CampaignList []ProductCampaign `json:"campaign_list"`
}

// ========== GetProductCampaignDailyPerformance ==========

type GetProductCampaignDailyPerformanceRequest struct {
	StartDate      string `json:"start_date"`       // DD-MM-YYYY
	EndDate        string `json:"end_date"`         // DD-MM-YYYY
	CampaignIdList string `json:"campaign_id_list"` // comma separated
}

type GetProductCampaignDailyPerformanceResponse struct {
	CommonResponse
	Response ProductCampaignPerformance `json:"response"`
}

// ========== GetProductCampaignHourlyPerformance ==========

type GetProductCampaignHourlyPerformanceRequest struct {
	PerformanceDate string `json:"performance_date"` // DD-MM-YYYY
	CampaignIdList  string `json:"campaign_id_list"` // comma separated
}

type GetProductCampaignHourlyPerformanceResponse struct {
	CommonResponse
	Response ProductCampaignPerformance `json:"response"`
}

// ========== GetProductLevelCampaignIdList ==========

type GetProductLevelCampaignIdListRequest struct {
	AdType string `json:"ad_type,omitempty"` // all, auto, manual
	Offset int64  `json:"offset,omitempty"`
	Limit  int64  `json:"limit,omitempty"`
}

type ProductLevelCampaignIdItem struct {
	AdType     string `json:"ad_type"`
	CampaignId int64  `json:"campaign_id"`
	ItemId     int64  `json:"item_id"`
}

type GetProductLevelCampaignIdListResponse struct {
	CommonResponse
	Response struct {
		ShopId       int64                        `json:"shop_id"`
		Region       string                       `json:"region"`
		HasNextPage  bool                         `json:"has_next_page"`
		CampaignList []ProductLevelCampaignIdItem `json:"campaign_list"`
	} `json:"response"`
}

// ========== GetProductLevelCampaignSettingInfo ==========

type GetProductLevelCampaignSettingInfoRequest struct {
	CampaignIdList string `json:"campaign_id_list"` // comma separated
	InfoTypeList   string `json:"info_type_list"`   // 1=Common,2=ManualBidding,3=AutoBidding,4=AutoProductAds
}

type CampaignSettingKeyword struct {
	Keyword          string  `json:"keyword"`
	Status           string  `json:"status"`
	MatchType        string  `json:"match_type"`
	BidPricePerClick float64 `json:"bid_price_per_click"`
}

type CampaignSettingDiscoveryLocation struct {
	Location string  `json:"location"`
	Status   string  `json:"status"`
	BidPrice float64 `json:"bid_price"`
}

type CampaignSettingManualBidding struct {
	EnhancedCpc           bool                               `json:"enhanced_cpc"`
	SelectedKeywords      []CampaignSettingKeyword           `json:"selected_keywords"`
	DiscoveryAdsLocations []CampaignSettingDiscoveryLocation `json:"discovery_ads_locations"`
}

type CampaignSettingAutoBidding struct {
	RoasTarget float64 `json:"roas_target"`
}

type CampaignSettingProductInfo struct {
	ProductName string `json:"product_name"`
	Status      string `json:"status"`
	ItemId      int64  `json:"item_id"`
}

type CampaignSettingDuration struct {
	StartTime int64 `json:"start_time"`
	EndTime   int64 `json:"end_time"`
}

type CampaignSettingCommonInfo struct {
	AdType            string                   `json:"ad_type"`
	AdName            string                   `json:"ad_name"`
	CampaignStatus    string                   `json:"campaign_status"`
	BiddingMethod     string                   `json:"bidding_method"`
	CampaignPlacement string                   `json:"campaign_placement"`
	CampaignBudget    float64                  `json:"campaign_budget"`
	CampaignDuration  *CampaignSettingDuration `json:"campaign_duration"`
	ItemIdList        []int64                  `json:"item_id_list"`
}

type CampaignSettingInfo struct {
	CampaignId         int64                         `json:"campaign_id"`
	CommonInfo         *CampaignSettingCommonInfo    `json:"common_info"`
	ManualBiddingInfo  *CampaignSettingManualBidding `json:"manual_bidding_info"`
	AutoBiddingInfo    *CampaignSettingAutoBidding   `json:"auto_bidding_info"`
	AutoProductAdsInfo []CampaignSettingProductInfo  `json:"auto_product_ads_info"`
}

type GetProductLevelCampaignSettingInfoResponse struct {
	CommonResponse
	Response struct {
		ShopId       int64                 `json:"shop_id"`
		Region       string                `json:"region"`
		CampaignList []CampaignSettingInfo `json:"campaign_list"`
	} `json:"response"`
}

// ========== GetGmsCampaignPerformance ==========

type GetGmsCampaignPerformanceRequest struct {
	CampaignId int64  `json:"campaign_id,omitempty"`
	StartDate  string `json:"start_date"` // DD-MM-YYYY
	EndDate    string `json:"end_date"`   // DD-MM-YYYY
}

type GmsCampaignReport struct {
	BroadCir          float64 `json:"broad_cir"`
	BroadGmv          float64 `json:"broad_gmv"`
	BroadOrder        int64   `json:"broad_order"`
	BroadOrderAmount  int64   `json:"broad_order_amount"`
	BroadRoi          float64 `json:"broad_roi"`
	Clicks            int64   `json:"clicks"`
	Expense           float64 `json:"expense"`
	Cpc               float64 `json:"cpc"`
	Cpdc              float64 `json:"cpdc"`
	Cr                float64 `json:"cr"`
	DirectCr          float64 `json:"direct_cr"`
	DirectCir         float64 `json:"direct_cir"`
	DirectOrder       int64   `json:"direct_order"`
	DirectOrderAmount int64   `json:"direct_order_amount"`
	DirectRoi         float64 `json:"direct_roi"`
	Impression        float64 `json:"impression"`
}

type GetGmsCampaignPerformanceResponse struct {
	CommonResponse
	Response struct {
		CampaignId int64             `json:"campaign_id"`
		Report     GmsCampaignReport `json:"report"`
	} `json:"response"`
}
