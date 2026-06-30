package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type AccessTradeService struct {
	BaseURL       string
	Token         string
	ScaleoBaseURL string
	ScaleoApiKey  string
	Client        *http.Client
}

func NewAccessTradeService() *AccessTradeService {
	return &AccessTradeService{
		BaseURL:       os.Getenv("ACCESSTRADE_API_URL"),
		Token:         os.Getenv("ACCESSTRADE_API_TOKEN"),
		ScaleoBaseURL: os.Getenv("SCALEO_API_URL"),
		ScaleoApiKey:  os.Getenv("SCALEO_API_KEY"),
		Client:        &http.Client{},
	}
}

func (s *AccessTradeService) GetTikTokShopProducts(queryParams url.Values) (interface{}, error) {
	fullURL := fmt.Sprintf("%s/v2/tiktokshop_product_feeds?%s", s.BaseURL, queryParams.Encode())

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", s.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("partner API returned status %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if data, ok := result["data"]; ok {
		return data, nil
	}

	return result, nil
}

func (s *AccessTradeService) preGenerateClickID(affiliateID string, offerID string, userAgent string, clientIP string, productLink string) (string, error) {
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

func (s *AccessTradeService) CreateTikTokTrackingLink(detailLink string, affiliateID string, offerID string, userAgent string, clientIP string) (interface{}, error) {
	detailLink = strings.TrimSpace(detailLink)
	clickID, err := s.preGenerateClickID(affiliateID, offerID, userAgent, clientIP, detailLink)
	if err != nil {
		return nil, fmt.Errorf("failed to pre-generate click ID: %v", err)
	}

	atURL := fmt.Sprintf("%s/v2/tiktokshop_product_feeds/create_link", s.BaseURL)

	payload := map[string]string{
		"product_url":  detailLink,
		"utm_campaign": affiliateID,
		"utm_content":  clickID,
	}
	jsonPayload, _ := json.Marshal(payload)

	fmt.Printf("[AccessTrade API Request] URL: %s, Body: %s\n", atURL, string(jsonPayload))

	respData, err := s.callAccessTradeTrackingAPI(atURL, jsonPayload)
	if err != nil {
		fmt.Printf("[AccessTrade API Error]: %v\n", err)
		return nil, err
	}

	var affURL string
	var affShortURL string
	if m, ok := respData.(map[string]interface{}); ok {
		if link, ok := m["aff_url"].(string); ok {
			affURL = link
		} else if link, ok := m["tracking_link"].(string); ok {
			affURL = link
		}
		if shortLink, ok := m["aff_short_url"].(string); ok {
			affShortURL = shortLink
		}
	} else if sLink, ok := respData.(string); ok {
		affURL = sLink
	}

	if affURL == "" {
		return nil, fmt.Errorf("failed to get tracking link from AccessTrade response")
	}

	if u, err := url.Parse(affURL); err == nil {
		q := u.Query()
		q.Set("utm_campaign", affiliateID)
		q.Set("utm_content", clickID)
		u.RawQuery = q.Encode()
		affURL = u.String()
	}

	if affShortURL == "" {
		affShortURL, _ = s.getShortLink(affURL)
	}

	return map[string]interface{}{
		"aff_url":       affURL,
		"aff_short_url": affShortURL,
	}, nil
}

func (s *AccessTradeService) getShortLink(longURL string) (string, error) {
	resp, err := http.Get("http://tinyurl.com/api-create.php?url=" + url.QueryEscape(longURL))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (s *AccessTradeService) callAccessTradeTrackingAPI(url string, payload []byte) (interface{}, error) {
	req, err := http.NewRequest("POST", url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", s.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("accesstrade API returned status %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if data, ok := result["data"]; ok {
		return data, nil
	}

	return result, nil
}
