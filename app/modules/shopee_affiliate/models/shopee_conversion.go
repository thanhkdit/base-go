package models

type ShopeeConversionOrderItem struct {
	ShopId                     int64  `json:"shopId"`
	ShopName                   string `json:"shopName"`
	CompleteTime               int    `json:"completeTime"`
	ItemId                     int64  `json:"itemId"`
	ItemName                   string `json:"itemName"`
	ItemPrice                  string `json:"itemPrice"`
	ActualAmount               string `json:"actualAmount"`
	Qty                        int    `json:"qty"`
	ImageUrl                   string `json:"imageUrl"`
	ItemCommission             string `json:"itemCommission"`
	GrossBrandCommission       string `json:"grossBrandCommission"`
	ItemTotalCommission        string `json:"itemTotalCommission"`
	ItemSellerCommission       string `json:"itemSellerCommission"`
	ItemSellerCommissionRate   string `json:"itemSellerCommissionRate"`
	ItemShopeeCommissionCapped string `json:"itemShopeeCommissionCapped"`
	ItemShopeeCommissionRate   string `json:"itemShopeeCommissionRate"`
	ItemNotes                  string `json:"itemNotes"`
	ChannelType                string `json:"channelType"`
	AttributionType            string `json:"attributionType"`
	GlobalCategoryLv1Name      string `json:"globalCategoryLv1Name"`
	GlobalCategoryLv2Name      string `json:"globalCategoryLv2Name"`
	GlobalCategoryLv3Name      string `json:"globalCategoryLv3Name"`
	RefundAmount               string `json:"refundAmount"`
	FraudStatus                string `json:"fraudStatus"`
	ModelId                    int64  `json:"modelId"`
	PromotionId                string `json:"promotionId"`
}

type ShopeeConversionOrder struct {
	OrderId     string                      `json:"orderId"`
	OrderStatus string                      `json:"orderStatus"`
	ShopType    string                      `json:"shopType"`
	Items       []ShopeeConversionOrderItem `json:"items"`
}

type ShopeeConversionNode struct {
	PurchaseTime             int64                   `json:"purchaseTime"`
	ClickTime                int64                   `json:"clickTime"`
	CheckoutId               int64                   `json:"checkoutId"`
	ConversionId             int64                   `json:"conversionId"`
	ConversionStatus         string                  `json:"conversionStatus"`
	GrossCommission          string                  `json:"grossCommission"`
	CappedCommission         string                  `json:"cappedCommission"`
	TotalBrandCommission     string                  `json:"totalBrandCommission"`
	EstimatedTotalCommission string                  `json:"estimatedTotalCommission"`
	ShopeeCommissionCapped   string                  `json:"shopeeCommissionCapped"`
	SellerCommission         string                  `json:"sellerCommission"`
	TotalCommission          string                  `json:"totalCommission"`
	BuyerType                string                  `json:"buyerType"`
	UtmContent               string                  `json:"utmContent"`
	Device                   string                  `json:"device"`
	Referrer                 string                  `json:"referrer"`
	Orders                   []ShopeeConversionOrder `json:"orders"`
}

type ShopeeConversionPageInfo struct {
	Limit       int    `json:"limit"`
	HasNextPage bool   `json:"hasNextPage"`
	ScrollId    string `json:"scrollId"`
}

type ShopeeConversionReportResponse struct {
	Nodes    []ShopeeConversionNode   `json:"nodes"`
	PageInfo ShopeeConversionPageInfo `json:"pageInfo"`
}

type ShopeeConversionReportGraphQLData struct {
	ConversionReport ShopeeConversionReportResponse `json:"conversionReport"`
}

type ShopeeConversionReportGraphQLResponse struct {
	Data   ShopeeConversionReportGraphQLData `json:"data"`
	Errors []ShopeeGraphQLError              `json:"errors"`
}

type ShopeeConversionReportRequest struct {
	PurchaseTimeStart   *int64   `json:"purchaseTimeStart" form:"purchaseTimeStart"`
	PurchaseTimeEnd     *int64   `json:"purchaseTimeEnd" form:"purchaseTimeEnd"`
	CompleteTimeStart   *int64   `json:"completeTimeStart" form:"completeTimeStart"`
	CompleteTimeEnd     *int64   `json:"completeTimeEnd" form:"completeTimeEnd"`
	ShopName            string   `json:"shopName" form:"shopName"`
	ShopId              *int64   `json:"shopId" form:"shopId"`
	ShopType            []string `json:"shopType" form:"shopType"`
	CheckoutId          *int64   `json:"checkoutId" form:"checkoutId"`
	ConversionId        *int64   `json:"conversionId" form:"conversionId"`
	ConversionStatus    string   `json:"conversionStatus" form:"conversionStatus"`
	OrderId             string   `json:"orderId" form:"orderId"`
	ProductName         string   `json:"productName" form:"productName"`
	ProductId           *int64   `json:"productId" form:"productId"`
	CategoryLv1Id       *int64   `json:"categoryLv1Id" form:"categoryLv1Id"`
	CategoryLv2Id       *int64   `json:"categoryLv2Id" form:"categoryLv2Id"`
	CategoryLv3Id       *int64   `json:"categoryLv3Id" form:"categoryLv3Id"`
	CategoryType        string   `json:"categoryType" form:"categoryType"`
	OrderStatus         string   `json:"orderStatus" form:"orderStatus"`
	BuyerType           string   `json:"buyerType" form:"buyerType"`
	AttributionType     string   `json:"attributionType" form:"attributionType"`
	Device              string   `json:"device" form:"device"`
	Limit               *int     `json:"limit" form:"limit"`
	ProductType         string   `json:"productType" form:"productType"`
	FraudStatus         string   `json:"fraudStatus" form:"fraudStatus"`
	ScrollId            string   `json:"scrollId" form:"scrollId"`
	CampaignPartnerName string   `json:"campaignPartnerName" form:"campaignPartnerName"`
	CampaignType        string   `json:"campaignType" form:"campaignType"`
}
