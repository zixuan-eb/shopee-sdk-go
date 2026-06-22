package models

type GetItemListRequest struct {
	Offset         int64    `json:"offset"`
	PageSize       int64    `json:"page_size"`
	UpdateTimeFrom int64    `json:"update_time_from,omitempty"`
	UpdateTimeTo   int64    `json:"update_time_to,omitempty"`
	ItemStatus     []string `json:"item_status"`
}

type GetItemListResponse struct {
	CommonResponse
	Response struct {
		Item []struct {
			ItemID     int64  `json:"item_id"`
			ItemStatus string `json:"item_status"`
			UpdateTime int64  `json:"update_time"`
			Tag        struct {
				Kit bool `json:"kit"`
			} `json:"tag"`
		} `json:"item"`
		TotalCount  int64 `json:"total_count"`
		HasNextPage bool  `json:"has_next_page"`
		NextOffset  int64 `json:"next_offset"`
	} `json:"response"`
}

type GetItemBaseInfoRequest struct {
	ItemIDList          []int64 `json:"item_id_list"`
	NeedTaxInfo         bool    `json:"need_tax_info,omitempty"`
	NeedComplaintPolicy bool    `json:"need_complaint_policy,omitempty"`
}

type GetItemBaseInfoResponse struct {
	CommonResponse
	Response struct {
		ItemList []struct {
			ItemID      int64  `json:"item_id"`
			CategoryID  int64  `json:"category_id"`
			ItemName    string `json:"item_name"`
			Description string `json:"description"`
			ItemSku     string `json:"item_sku"`
			CreateTime  int64  `json:"create_time"`
			UpdateTime  int64  `json:"update_time"`
			PriceInfo   []struct {
				Currency      string  `json:"currency"`
				OriginalPrice float64 `json:"original_price"`
				CurrentPrice  float64 `json:"current_price"`
			} `json:"price_info"`
			Image struct {
				ImageUrlList []string `json:"image_url_list"`
			} `json:"image"`
			Weight    string `json:"weight"`
			Dimension struct {
				PackageLength int `json:"package_length"`
				PackageWidth  int `json:"package_width"`
				PackageHeight int `json:"package_height"`
			} `json:"dimension"`
			ItemStatus  string `json:"item_status"`
			HasModel    bool   `json:"has_model"`
			PromotionID int64  `json:"promotion_id"`
			Brand       struct {
				BrandID           int64  `json:"brand_id"`
				OriginalBrandName string `json:"original_brand_name"`
			} `json:"brand"`
			StockInfoV2 struct {
				SummaryInfo struct {
					TotalReservedStock  int `json:"total_reserved_stock"`
					TotalAvailableStock int `json:"total_available_stock"`
				} `json:"summary_info"`
			} `json:"stock_info_v2"`
			DescriptionType string `json:"description_type"`
			DescriptionInfo struct {
				ExtendedDescription struct {
					FieldList []struct {
						FieldType string `json:"field_type"`
						Text      string `json:"text"`
						ImageInfo struct {
							ImageID  string `json:"image_id"`
							ImageURL string `json:"image_url"`
						} `json:"image_info"`
					} `json:"field_list"`
				} `json:"extended_description"`
			} `json:"description_info"`
			AttributeList []struct {
				AttributeID           int64  `json:"attribute_id"`
				OriginalAttributeName string `json:"original_attribute_name"`
				AttributeValueList    []struct {
					ValueID           int64  `json:"value_id"`
					OriginalValueName string `json:"original_value_name"`
					ValueUnit         string `json:"value_unit"`
				} `json:"attribute_value_list"`
				IsMandatory bool `json:"is_mandatory"`
			} `json:"attribute_list"`
			LogisticInfo []struct {
				LogisticID           int64   `json:"logistic_id"`
				LogisticName         string  `json:"logistic_name"`
				Enabled              bool    `json:"enabled"`
				IsFree               bool    `json:"is_free"`
				EstimatedShippingFee float64 `json:"estimated_shipping_fee"`
			} `json:"logistic_info"`
			PreOrder struct {
				IsPreOrder bool  `json:"is_pre_order"`
				DaysToShip int32 `json:"days_to_ship"`
			} `json:"pre_order"`
			Condition         string `json:"condition"`
			ItemDangerous     int32  `json:"item_dangerous"`
			PurchaseLimitInfo struct {
				MinPurchaseLimit int32 `json:"min_purchase_limit"`
			} `json:"purchase_limit_info"`
		} `json:"item_list"`
	} `json:"response"`
}

type GetItemExtraInfoRequest struct {
	ItemIDList []int64 `json:"item_id_list"`
}

type GetItemExtraInfoResponse struct {
	CommonResponse
	Response struct {
		ItemList []struct {
			ItemID       int64   `json:"item_id"`
			Sale         int32   `json:"sale"`
			Views        int32   `json:"views"`
			Likes        int32   `json:"likes"`
			RatingStar   float64 `json:"rating_star"`
			CommentCount int32   `json:"comment_count"`
		} `json:"item_list"`
	} `json:"response"`
}

type GetModelListRequest struct {
	ItemID int64 `json:"item_id"`
}

type GetModelListResponse struct {
	CommonResponse
	Response struct {
		TierVariation []struct {
			OptionList []struct {
				Option string `json:"option"`
				Image  struct {
					ImageID  string `json:"image_id"`
					ImageURL string `json:"image_url"`
				} `json:"image"`
			} `json:"option_list"`
			Name string `json:"name"`
		} `json:"tier_variation"`
		Model []struct {
			ModelID   int64 `json:"model_id"`
			TierIndex []int `json:"tier_index"`
			PriceInfo []struct {
				Currency      string  `json:"currency"`
				CurrentPrice  float64 `json:"current_price"`
				OriginalPrice float64 `json:"original_price"`
			} `json:"price_info"`
			ModelSku    string `json:"model_sku"`
			ModelStatus string `json:"model_status"`
			StockInfoV2 struct {
				SummaryInfo struct {
					TotalReservedStock  int `json:"total_reserved_stock"`
					TotalAvailableStock int `json:"total_available_stock"`
				} `json:"summary_info"`
			} `json:"stock_info_v2"`
		} `json:"model"`
	} `json:"response"`
}
