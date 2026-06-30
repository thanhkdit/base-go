package services

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"go-base-api/app/modules/shopee_affiliate/models"
)

type ShopeeAffiliateService struct {
	AppID         string
	Secret        string
	BaseURL       string
	ScaleoBaseURL string
	ScaleoApiKey  string
	Client        *http.Client
}

func NewShopeeAffiliateService() *ShopeeAffiliateService {
	appID := os.Getenv("SHOPEE_AFFILIATE_APP_ID")
	if appID == "" {
		appID = "17107970000"
	}
	secret := os.Getenv("SHOPEE_AFFILIATE_SECRET")
	if secret == "" {
		secret = "5N4DCBLFNAZ4Z6UBMYHVL6ZOBROQCSM6"
	}
	baseURL := os.Getenv("SHOPEE_AFFILIATE_BASE_URL")
	if baseURL == "" {
		baseURL = "https://open-api.affiliate.shopee.vn/graphql"
	}

	return &ShopeeAffiliateService{
		AppID:         appID,
		Secret:        secret,
		BaseURL:       baseURL,
		ScaleoBaseURL: os.Getenv("SCALEO_API_URL"),
		ScaleoApiKey:  os.Getenv("SCALEO_API_KEY"),
		Client:        &http.Client{Timeout: 10 * time.Second},
	}
}

// GenerateSignature generates the SHA256 signature required by Shopee Affiliate API
func (s *ShopeeAffiliateService) GenerateSignature(payloadBytes []byte, timestamp string) string {
	signatureFactor := s.AppID + timestamp + string(payloadBytes) + s.Secret
	hasher := sha256.New()
	hasher.Write([]byte(signatureFactor))
	return hex.EncodeToString(hasher.Sum(nil))
}

// CallGraphQL makes a GraphQL query to Shopee with variables
func (s *ShopeeAffiliateService) CallGraphQL(query string, variables map[string]interface{}) (map[string]interface{}, error) {
	payload := map[string]interface{}{
		"query": query,
	}
	if len(variables) > 0 {
		payload["variables"] = variables
	}
	return s.CallShopeeAPI(payload)
}

// GetProductOffers fetches the list of products/offers from Shopee Affiliate API as a typed response
func (s *ShopeeAffiliateService) GetProductOffers(req models.ShopeeProductOffersRequest) (*models.ShopeeProductOfferResponse, error) {
	variables := map[string]interface{}{
		"page":  req.Page,
		"limit": req.Limit,
	}

	varDefs := []string{
		"$page: Int",
		"$limit: Int",
	}
	args := []string{
		"page: $page",
		"limit: $limit",
	}

	if req.Keyword != "" {
		varDefs = append(varDefs, "$keyword: String")
		args = append(args, "keyword: $keyword")
		variables["keyword"] = req.Keyword
	}
	if req.ShopID != nil {
		varDefs = append(varDefs, "$shopId: Int64")
		args = append(args, "shopId: $shopId")
		variables["shopId"] = *req.ShopID
	}
	if req.ItemID != nil {
		varDefs = append(varDefs, "$itemId: Int64")
		args = append(args, "itemId: $itemId")
		variables["itemId"] = *req.ItemID
	}
	if req.ProductCatID != nil {
		varDefs = append(varDefs, "$productCatId: Int")
		args = append(args, "productCatId: $productCatId")
		variables["productCatId"] = *req.ProductCatID
	}
	if listTypeVal := parseListType(req.ListType); listTypeVal != nil {
		varDefs = append(varDefs, "$listType: Int")
		args = append(args, "listType: $listType")
		variables["listType"] = *listTypeVal
	}
	if req.MatchID != nil {
		varDefs = append(varDefs, "$matchId: Int64")
		args = append(args, "matchId: $matchId")
		variables["matchId"] = *req.MatchID
	}
	if sortTypeVal := parseSortType(req.SortType); sortTypeVal != nil {
		varDefs = append(varDefs, "$sortType: Int")
		args = append(args, "sortType: $sortType")
		variables["sortType"] = *sortTypeVal
	}
	if req.IsAMSOffer != nil {
		varDefs = append(varDefs, "$isAMSOffer: Boolean")
		args = append(args, "isAMSOffer: $isAMSOffer")
		variables["isAMSOffer"] = *req.IsAMSOffer
	}
	if req.IsKeySeller != nil {
		varDefs = append(varDefs, "$isKeySeller: Boolean")
		args = append(args, "isKeySeller: $isKeySeller")
		variables["isKeySeller"] = *req.IsKeySeller
	}

	query := fmt.Sprintf(`query(%s) {
		productOfferV2(%s) {
			nodes {
				itemId
				commissionRate
				sellerCommissionRate
				shopeeCommissionRate
				commission
				sales
				priceMax
				priceMin
				productCatIds
				ratingStar
				priceDiscountRate
				imageUrl
				productName
				shopId
				shopName
				shopType
				productLink
				offerLink
				periodStartTime
				periodEndTime
			}
			pageInfo {
				page
				limit
				hasNextPage
			}
		}
	}`, strings.Join(varDefs, ", "), strings.Join(args, ", "))

	payload := map[string]interface{}{
		"query":     query,
		"variables": variables,
	}

	respBytes, err := s.callShopeeAPIInternal(payload)
	if err != nil {
		return nil, err
	}

	var gqlResp models.ShopeeGraphQLResponse
	if err := json.Unmarshal(respBytes, &gqlResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal GraphQL response: %w, raw response: %s", err, string(respBytes))
	}

	if len(gqlResp.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", gqlResp.Errors[0].Message)
	}

	return &gqlResp.Data.ProductOfferV2, nil
}

// GenerateShortLink generates a Shopee Affiliate short link from an origin URL
func (s *ShopeeAffiliateService) GenerateShortLink(req models.ShopeeShortLinkRequest) (string, error) {
	query := `mutation($originUrl: String!, $subIds: [String!]) {
		generateShortLink(input: { originUrl: $originUrl, subIds: $subIds }) {
			shortLink
		}
	}`

	variables := map[string]interface{}{
		"originUrl": req.OriginURL,
	}
	if len(req.SubIDs) > 0 {
		variables["subIds"] = req.SubIDs
	}

	payload := map[string]interface{}{
		"query":     query,
		"variables": variables,
	}

	respBytes, err := s.callShopeeAPIInternal(payload)
	if err != nil {
		return "", err
	}

	var gqlResp models.ShopeeShortLinkGraphQLResponse
	if err := json.Unmarshal(respBytes, &gqlResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal short link response: %w, raw response: %s", err, string(respBytes))
	}

	if len(gqlResp.Errors) > 0 {
		return "", fmt.Errorf("graphql error: %s", gqlResp.Errors[0].Message)
	}

	return gqlResp.Data.GenerateShortLink.ShortLink, nil
}

func (s *ShopeeAffiliateService) preGenerateClickID(affiliateID string, offerID string, userAgent string, clientIP string, productLink string) (string, error) {
	dummyDeepLink := "https://dinos.vn?utm_campaign={affiliate_id}&utm_content={click_id}"
	if productLink != "" {
		formattedProductLink := productLink
		if idx := strings.Index(formattedProductLink, "?"); idx != -1 {
			formattedProductLink = formattedProductLink[:idx]
		}
		dummyDeepLink = fmt.Sprintf("%s&product_link=%s", dummyDeepLink, url.QueryEscape(formattedProductLink))
	}
	clickURL := fmt.Sprintf("%s/click?a=%s&o=%s&return=click_id&deep_link=%s", s.ScaleoBaseURL, affiliateID, offerID, url.QueryEscape(dummyDeepLink))

	req, err := http.NewRequest("GET", clickURL, nil)
	if err != nil {
		return "", err
	}

	if userAgent != "" {
		req.Header.Set("User-Agent", userAgent)
	}
	if clientIP != "" {
		req.Header.Set("X-Forwarded-For", clientIP)
	}

	resp, err := s.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code from tracker: %d, response: %s", resp.StatusCode, string(body))
	}

	var clickResp struct {
		ClickID string `json:"click_id"`
	}
	if err := json.Unmarshal(body, &clickResp); err != nil {
		return "", fmt.Errorf("failed to parse click JSON response: %v, body: %s", err, string(body))
	}

	if clickResp.ClickID == "" {
		return "", fmt.Errorf("empty click_id received from tracker: %s", string(body))
	}

	return clickResp.ClickID, nil
}

// CreateShopeeTrackingLink generates a Shopee Affiliate tracking link with click_id, affiliate_id, and offer_id in subIds
func (s *ShopeeAffiliateService) CreateShopeeTrackingLink(productLink string, affiliateID string, offerID string, userAgent string, clientIP string) (interface{}, error) {
	productLink = strings.TrimSpace(productLink)
	clickID, err := s.preGenerateClickID(affiliateID, offerID, userAgent, clientIP, productLink)
	if err != nil {
		return nil, fmt.Errorf("failed to pre-generate click ID: %w", err)
	}

	// s1 = click_id, s2 = affiliate_id, s3 = offer_id
	req := models.ShopeeShortLinkRequest{
		OriginURL: productLink,
		SubIDs:    []string{clickID, affiliateID, offerID},
	}

	shortLink, err := s.GenerateShortLink(req)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"aff_url":       shortLink,
		"aff_short_url": shortLink,
	}, nil
}

func parseListType(val string) *int {
	if val == "" {
		return nil
	}
	if i, err := strconv.Atoi(val); err == nil {
		return &i
	}
	var mapped int
	switch val {
	case "ALL":
		mapped = 0
	case "HIGHEST_COMMISSION":
		mapped = 1
	case "TOP_PERFORMING":
		mapped = 2
	case "LANDING_CATEGORY":
		mapped = 3
	case "DETAIL_CATEGORY":
		mapped = 4
	case "DETAIL_SHOP":
		mapped = 5
	case "DETAIL_COLLECTION":
		mapped = 6
	default:
		return nil
	}
	return &mapped
}

func parseSortType(val string) *int {
	if val == "" {
		return nil
	}
	if i, err := strconv.Atoi(val); err == nil {
		return &i
	}
	var mapped int
	switch val {
	case "RELEVANCE_DESC":
		mapped = 1
	case "ITEM_SOLD_DESC":
		mapped = 2
	case "PRICE_DESC":
		mapped = 3
	case "PRICE_ASC":
		mapped = 4
	case "COMMISSION_DESC":
		mapped = 5
	default:
		return nil
	}
	return &mapped
}

// callShopeeAPIInternal performs the HTTP request and returns the raw response body bytes
func (s *ShopeeAffiliateService) callShopeeAPIInternal(queryPayload map[string]interface{}) ([]byte, error) {
	payloadBytes, err := json.Marshal(queryPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query payload: %w", err)
	}

	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	signature := s.GenerateSignature(payloadBytes, timestamp)

	req, err := http.NewRequest("POST", s.BaseURL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create http request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("SHA256 Credential=%s, Timestamp=%s, Signature=%s", s.AppID, timestamp, signature))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("shopee API returned status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// CallShopeeAPI makes a request to the Shopee Affiliate GraphQL API and returns a generic map
func (s *ShopeeAffiliateService) CallShopeeAPI(queryPayload map[string]interface{}) (map[string]interface{}, error) {
	body, err := s.callShopeeAPIInternal(queryPayload)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w, response body: %s", err, string(body))
	}

	return result, nil
}

// GetConversionReport fetches a single page of conversion report data from Shopee Affiliate API
func (s *ShopeeAffiliateService) GetConversionReport(req models.ShopeeConversionReportRequest) (*models.ShopeeConversionReportResponse, error) {
	variables := map[string]interface{}{}
	var varDefs []string
	var args []string

	if req.PurchaseTimeStart != nil {
		varDefs = append(varDefs, "$purchaseTimeStart: Int64")
		args = append(args, "purchaseTimeStart: $purchaseTimeStart")
		variables["purchaseTimeStart"] = fmt.Sprintf("%d", *req.PurchaseTimeStart)
	}
	if req.PurchaseTimeEnd != nil {
		varDefs = append(varDefs, "$purchaseTimeEnd: Int64")
		args = append(args, "purchaseTimeEnd: $purchaseTimeEnd")
		variables["purchaseTimeEnd"] = fmt.Sprintf("%d", *req.PurchaseTimeEnd)
	}
	if req.CompleteTimeStart != nil {
		varDefs = append(varDefs, "$completeTimeStart: Int64")
		args = append(args, "completeTimeStart: $completeTimeStart")
		variables["completeTimeStart"] = fmt.Sprintf("%d", *req.CompleteTimeStart)
	}
	if req.CompleteTimeEnd != nil {
		varDefs = append(varDefs, "$completeTimeEnd: Int64")
		args = append(args, "completeTimeEnd: $completeTimeEnd")
		variables["completeTimeEnd"] = fmt.Sprintf("%d", *req.CompleteTimeEnd)
	}
	if req.ShopName != "" {
		varDefs = append(varDefs, "$shopName: String")
		args = append(args, "shopName: $shopName")
		variables["shopName"] = req.ShopName
	}
	if req.ShopId != nil {
		varDefs = append(varDefs, "$shopId: Int64")
		args = append(args, "shopId: $shopId")
		variables["shopId"] = fmt.Sprintf("%d", *req.ShopId)
	}
	if len(req.ShopType) > 0 {
		varDefs = append(varDefs, "$shopType: [String]")
		args = append(args, "shopType: $shopType")
		variables["shopType"] = req.ShopType
	}
	if req.CheckoutId != nil {
		varDefs = append(varDefs, "$checkoutId: Int64")
		args = append(args, "checkoutId: $checkoutId")
		variables["checkoutId"] = fmt.Sprintf("%d", *req.CheckoutId)
	}
	if req.ConversionId != nil {
		varDefs = append(varDefs, "$conversionId: Int64")
		args = append(args, "conversionId: $conversionId")
		variables["conversionId"] = fmt.Sprintf("%d", *req.ConversionId)
	}
	if req.ConversionStatus != "" {
		varDefs = append(varDefs, "$conversionStatus: String")
		args = append(args, "conversionStatus: $conversionStatus")
		variables["conversionStatus"] = req.ConversionStatus
	}
	if req.OrderId != "" {
		varDefs = append(varDefs, "$orderId: String")
		args = append(args, "orderId: $orderId")
		variables["orderId"] = req.OrderId
	}
	if req.ProductName != "" {
		varDefs = append(varDefs, "$productName: String")
		args = append(args, "productName: $productName")
		variables["productName"] = req.ProductName
	}
	if req.ProductId != nil {
		varDefs = append(varDefs, "$productId: Int64")
		args = append(args, "productId: $productId")
		variables["productId"] = fmt.Sprintf("%d", *req.ProductId)
	}
	if req.CategoryLv1Id != nil {
		varDefs = append(varDefs, "$categoryLv1Id: Int64")
		args = append(args, "categoryLv1Id: $categoryLv1Id")
		variables["categoryLv1Id"] = fmt.Sprintf("%d", *req.CategoryLv1Id)
	}
	if req.CategoryLv2Id != nil {
		varDefs = append(varDefs, "$categoryLv2Id: Int64")
		args = append(args, "categoryLv2Id: $categoryLv2Id")
		variables["categoryLv2Id"] = fmt.Sprintf("%d", *req.CategoryLv2Id)
	}
	if req.CategoryLv3Id != nil {
		varDefs = append(varDefs, "$categoryLv3Id: Int64")
		args = append(args, "categoryLv3Id: $categoryLv3Id")
		variables["categoryLv3Id"] = fmt.Sprintf("%d", *req.CategoryLv3Id)
	}
	if req.CategoryType != "" {
		varDefs = append(varDefs, "$categoryType: String")
		args = append(args, "categoryType: $categoryType")
		variables["categoryType"] = req.CategoryType
	}
	if req.OrderStatus != "" {
		varDefs = append(varDefs, "$orderStatus: String")
		args = append(args, "orderStatus: $orderStatus")
		variables["orderStatus"] = req.OrderStatus
	}
	if req.BuyerType != "" {
		varDefs = append(varDefs, "$buyerType: String")
		args = append(args, "buyerType: $buyerType")
		variables["buyerType"] = req.BuyerType
	}
	if req.AttributionType != "" {
		varDefs = append(varDefs, "$attributionType: String")
		args = append(args, "attributionType: $attributionType")
		variables["attributionType"] = req.AttributionType
	}
	if req.Device != "" {
		varDefs = append(varDefs, "$device: String")
		args = append(args, "device: $device")
		variables["device"] = req.Device
	}
	if req.Limit != nil {
		varDefs = append(varDefs, "$limit: Int")
		args = append(args, "limit: $limit")
		variables["limit"] = *req.Limit
	}
	if req.ProductType != "" {
		varDefs = append(varDefs, "$productType: String")
		args = append(args, "productType: $productType")
		variables["productType"] = req.ProductType
	}
	if req.FraudStatus != "" {
		varDefs = append(varDefs, "$fraudStatus: String")
		args = append(args, "fraudStatus: $fraudStatus")
		variables["fraudStatus"] = req.FraudStatus
	}
	if req.ScrollId != "" {
		varDefs = append(varDefs, "$scrollId: String")
		args = append(args, "scrollId: $scrollId")
		variables["scrollId"] = req.ScrollId
	}
	if req.CampaignPartnerName != "" {
		varDefs = append(varDefs, "$campaignPartnerName: String")
		args = append(args, "campaignPartnerName: $campaignPartnerName")
		variables["campaignPartnerName"] = req.CampaignPartnerName
	}
	if req.CampaignType != "" {
		varDefs = append(varDefs, "$campaignType: String")
		args = append(args, "campaignType: $campaignType")
		variables["campaignType"] = req.CampaignType
	}

	var query string
	if len(varDefs) > 0 {
		query = fmt.Sprintf(`query(%s) {
			conversionReport(%s) {
				nodes {
					purchaseTime
					clickTime
					checkoutId
					conversionId
					conversionStatus
					grossCommission
					cappedCommission
					totalBrandCommission
					estimatedTotalCommission
					shopeeCommissionCapped
					sellerCommission
					totalCommission
					buyerType
					utmContent
					device
					referrer
					orders {
						orderId
						orderStatus
						shopType
						items {
							shopId
							shopName
							completeTime
							itemId
							itemName
							itemPrice
							actualAmount
							qty
							imageUrl
							itemCommission
							grossBrandCommission
							itemTotalCommission
							itemSellerCommission
							itemSellerCommissionRate
							itemShopeeCommissionCapped
							itemShopeeCommissionRate
							itemNotes
							channelType
							attributionType
							globalCategoryLv1Name
							globalCategoryLv2Name
							globalCategoryLv3Name
							refundAmount
							fraudStatus
							modelId
							promotionId
						}
					}
				}
				pageInfo {
					limit
					hasNextPage
					scrollId
				}
			}
		}`, strings.Join(varDefs, ", "), strings.Join(args, ", "))
	} else {
		query = `{
			conversionReport {
				nodes {
					purchaseTime
					clickTime
					checkoutId
					conversionId
					conversionStatus
					grossCommission
					cappedCommission
					totalBrandCommission
					estimatedTotalCommission
					shopeeCommissionCapped
					sellerCommission
					totalCommission
					buyerType
					utmContent
					device
					referrer
					orders {
						orderId
						orderStatus
						shopType
						items {
							shopId
							shopName
							completeTime
							itemId
							itemName
							itemPrice
							actualAmount
							qty
							imageUrl
							itemCommission
							grossBrandCommission
							itemTotalCommission
							itemSellerCommission
							itemSellerCommissionRate
							itemShopeeCommissionCapped
							itemShopeeCommissionRate
							itemNotes
							channelType
							attributionType
							globalCategoryLv1Name
							globalCategoryLv2Name
							globalCategoryLv3Name
							refundAmount
							fraudStatus
							modelId
							promotionId
						}
					}
				}
				pageInfo {
					limit
					hasNextPage
					scrollId
				}
			}
		}`
	}

	payload := map[string]interface{}{
		"query": query,
	}
	if len(variables) > 0 {
		payload["variables"] = variables
	}

	respBytes, err := s.callShopeeAPIInternal(payload)
	if err != nil {
		return nil, err
	}

	var gqlResp models.ShopeeConversionReportGraphQLResponse
	if err := json.Unmarshal(respBytes, &gqlResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal GraphQL response: %w, raw response: %s", err, string(respBytes))
	}

	if len(gqlResp.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", gqlResp.Errors[0].Message)
	}

	return &gqlResp.Data.ConversionReport, nil
}

// GetAllConversionReports retrieves all pages of the conversion report using scrollId
func (s *ShopeeAffiliateService) GetAllConversionReports(req models.ShopeeConversionReportRequest) ([]models.ShopeeConversionNode, error) {
	var allNodes []models.ShopeeConversionNode

	// Set limit to maximum of 500 for efficiency
	maxLimit := 500
	req.Limit = &maxLimit

	// Fetch first page
	report, err := s.GetConversionReport(req)
	if err != nil {
		return nil, err
	}

	if report == nil {
		return nil, nil
	}

	allNodes = append(allNodes, report.Nodes...)

	// Fetch subsequent pages using scrollId
	scrollId := report.PageInfo.ScrollId
	hasNext := report.PageInfo.HasNextPage

	for hasNext && scrollId != "" {
		// For subsequent requests, we only need to pass scrollId and limit
		nextReq := models.ShopeeConversionReportRequest{
			ScrollId: scrollId,
			Limit:    &maxLimit,
		}

		nextReport, err := s.GetConversionReport(nextReq)
		if err != nil {
			return allNodes, fmt.Errorf("failed fetching next page with scrollId %s: %w", scrollId, err)
		}

		if nextReport == nil || len(nextReport.Nodes) == 0 {
			break
		}

		allNodes = append(allNodes, nextReport.Nodes...)
		scrollId = nextReport.PageInfo.ScrollId
		hasNext = nextReport.PageInfo.HasNextPage

		// If we've reached the end or received empty nodes
		if !hasNext || scrollId == "" {
			break
		}
	}

	return allNodes, nil
}

// SendDinosPostback sends a conversion postback to Dinos API
func (s *ShopeeAffiliateService) SendDinosPostback(clickID string, status string, price float64, comment string) error {
	dinosURL := os.Getenv("DINOS_POSTBACK_URL")
	if dinosURL == "" {
		dinosURL = "https://api-dev.dinos.vn/api/v1/post_back_campaign_redirect"
	}

	parsedURL, err := url.Parse(dinosURL)
	if err != nil {
		return fmt.Errorf("failed to parse Dinos Postback URL: %w", err)
	}

	q := parsedURL.Query()
	q.Set("click_id", clickID)
	q.Set("status", status)
	q.Set("price", strconv.FormatFloat(price, 'f', -1, 64))
	q.Set("comment", comment)

	parsedURL.RawQuery = q.Encode()
	postbackURL := parsedURL.String()

	resp, err := s.Client.Get(postbackURL)
	if err != nil {
		return fmt.Errorf("dinos postback request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("dinos postback returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// SyncConversions fetches conversions from Shopee for the given start and end times, processes them, and sends simulated/real postbacks.
func (s *ShopeeAffiliateService) SyncConversions(start, end time.Time) (map[string]interface{}, error) {
	startUnix := start.Unix()
	endUnix := end.Unix()

	// 1. Fetch conversions by PurchaseTime (to get new/pending/completed orders placed in this range)
	reqPurchase := models.ShopeeConversionReportRequest{
		PurchaseTimeStart: &startUnix,
		PurchaseTimeEnd:   &endUnix,
	}
	purchaseData, err := s.GetAllConversionReports(reqPurchase)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch by purchase time: %w", err)
	}

	// 2. Fetch conversions by CompleteTime (to get any older orders completed in this range)
	reqComplete := models.ShopeeConversionReportRequest{
		CompleteTimeStart: &startUnix,
		CompleteTimeEnd:   &endUnix,
	}
	completeData, err := s.GetAllConversionReports(reqComplete)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch by complete time: %w", err)
	}

	// 3. Merge and deduplicate by ConversionId
	mergedMap := make(map[int64]models.ShopeeConversionNode)
	for _, conv := range purchaseData {
		mergedMap[conv.ConversionId] = conv
	}
	for _, conv := range completeData {
		mergedMap[conv.ConversionId] = conv
	}

	var data []models.ShopeeConversionNode
	for _, conv := range mergedMap {
		data = append(data, conv)
	}

	type PostbackStatus struct {
		ClickID string `json:"clickId"`
		Status  string `json:"status"`
		Price   string `json:"price"`
		Comment string `json:"comment"`
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	var postbacks []PostbackStatus

	for _, conv := range data {
		if conv.UtmContent == "" {
			continue
		}

		// Extract click_id (the first part of utmContent, which contains clickID-affiliateID)
		parts := strings.Split(conv.UtmContent, "-")
		clickID := parts[0]
		if clickID == "" {
			continue
		}

		// Map status to string using orderStatus from the first order (since conversionStatus is deprecated)
		orderStatus := "PENDING"
		if len(conv.Orders) > 0 {
			orderStatus = conv.Orders[0].OrderStatus
		}

		statusVal := "pending"
		switch orderStatus {
		case "COMPLETED":
			statusVal = "pre_approved"
		case "PENDING":
			statusVal = "pending"
		case "CANCELLED":
			statusVal = "rejected"
		}

		// Get totalCommission from conversion node and build comment (using orderId)
		totalPrice, _ := strconv.ParseFloat(conv.TotalCommission, 64)
		var commentParts []string
		for _, order := range conv.Orders {
			if order.OrderId != "" {
				commentParts = append(commentParts, order.OrderId)
			}
		}

		comment := ""
		if len(commentParts) > 0 {
			comment = strings.Join(commentParts, ",")
		}

		// Fire Dinos postback
		pbErr := s.SendDinosPostback(clickID, statusVal, totalPrice, comment)
		pbStatus := PostbackStatus{
			ClickID: clickID,
			Status:  statusVal,
			Price:   strconv.FormatFloat(totalPrice, 'f', -1, 64),
			Comment: comment,
			Success: pbErr == nil,
		}
		if pbErr != nil {
			pbStatus.Message = pbErr.Error()
		} else {
			pbStatus.Message = "Postback sent successfully"
		}
		postbacks = append(postbacks, pbStatus)
	}

	result := map[string]interface{}{
		"timeRange": map[string]string{
			"start": start.Format(time.RFC3339),
			"end":   end.Format(time.RFC3339),
		},
		"totalConversionsFetched": len(data),
		"postbacksTriggered":      len(postbacks),
		"postbacks":               postbacks,
		"conversions":             data,
	}

	return result, nil
}
