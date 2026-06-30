package models

import (
	"encoding/json"
	"fmt"
)

type ShopeeProductOffer struct {
	ItemID               int64    `json:"itemId"`
	CommissionRate       string   `json:"commissionRate"`
	SellerCommissionRate string   `json:"sellerCommissionRate"`
	ShopeeCommissionRate string   `json:"shopeeCommissionRate"`
	Commission           string   `json:"commission"`
	Sales                int32    `json:"sales"`
	PriceMax             string   `json:"priceMax"`
	PriceMin             string   `json:"priceMin"`
	ProductCatIds        []int    `json:"productCatIds"`
	RatingStar           string   `json:"ratingStar"`
	PriceDiscountRate    int      `json:"priceDiscountRate"`
	ImageURL             string   `json:"imageUrl"`
	ProductName          string   `json:"productName"`
	ShopID               int64    `json:"shopId"`
	ShopName             string   `json:"shopName"`
	ShopType             []int    `json:"shopType"`
	ProductLink          string   `json:"productLink"`
	OfferLink            string   `json:"offerLink"`
	PeriodStartTime      int64    `json:"periodStartTime"`
	PeriodEndTime        int64    `json:"periodEndTime"`
}

type ShopeePageInfo struct {
	Page        int  `json:"page"`
	Limit       int  `json:"limit"`
	HasNextPage bool `json:"hasNextPage"`
}

type ShopeeProductOfferResponse struct {
	Nodes    []ShopeeProductOffer `json:"nodes"`
	PageInfo ShopeePageInfo       `json:"pageInfo"`
}

type ShopeeProductGraphQLData struct {
	ProductOfferV2 ShopeeProductOfferResponse `json:"productOfferV2"`
}

type ShopeeGraphQLResponse struct {
	Data   ShopeeProductGraphQLData `json:"data"`
	Errors []ShopeeGraphQLError     `json:"errors"`
}

type ShopeeGraphQLError struct {
	Message    string                 `json:"message"`
	Locations  []interface{}          `json:"locations"`
	Extensions map[string]interface{} `json:"extensions"`
}

type ShopeeProductOffersRequest struct {
	ShopID       *int64  `json:"shopId" form:"shopId"`
	ItemID       *int64  `json:"itemId" form:"itemId"`
	ProductCatID *int32  `json:"productCatId" form:"productCatId"`
	ListType     string  `json:"listType" form:"listType"`
	MatchID      *int64  `json:"matchId" form:"matchId"`
	Keyword      string  `json:"keyword" form:"keyword"`
	SortType     string  `json:"sortType" form:"sortType"`
	Page         int     `json:"page" form:"page,default=1"`
	Limit        int     `json:"limit" form:"limit,default=10"`
	IsAMSOffer   *bool   `json:"isAMSOffer" form:"isAMSOffer"`
	IsKeySeller  *bool   `json:"isKeySeller" form:"isKeySeller"`
}

type ShopeeShortLinkRequest struct {
	OriginURL string        `json:"originUrl" binding:"required" form:"originUrl" json:"originUrl"`
	SubIDs    StringOrArray `json:"subIds" form:"subIds" json:"subIds"`
}

type ShopeeShortLinkData struct {
	ShortLink string `json:"shortLink"`
}

type ShopeeShortLinkMutationData struct {
	GenerateShortLink ShopeeShortLinkData `json:"generateShortLink"`
}

type ShopeeShortLinkGraphQLResponse struct {
	Data   ShopeeShortLinkMutationData `json:"data"`
	Errors []ShopeeGraphQLError        `json:"errors"`
}

type StringOrArray []string

func (s *StringOrArray) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		*s = []string{str}
		return nil
	}

	var arr []string
	if err := json.Unmarshal(data, &arr); err == nil {
		*s = arr
		return nil
	}

	return fmt.Errorf("failed to unmarshal StringOrArray from %s", string(data))
}

type ShopeeTrackingLinkRequest struct {
	ProductLink string      `json:"product_link" binding:"required"`
	OfferID     interface{} `json:"offer_id" binding:"required"`
}
