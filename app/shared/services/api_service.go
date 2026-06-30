package services

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"go-base-api/app/configs"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ApiService struct {
	BaseURL string
	Client  *http.Client
}

// NewApiService initializes the API service with the base URL from environment variables.
func NewApiService() *ApiService {
	baseURL := os.Getenv("SCALEO_API_URL")

	if baseURL == "" {
		panic("SCALEO_API_URL is not set in .env")
	}

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{Transport: tr}

	return &ApiService{
		BaseURL: baseURL,
		Client:  client,
	}
}

// MakeRequest is a generic method to make API requests with optional headers and params.
func (api *ApiService) MakeRequest(c *gin.Context, method, endpoint string, params map[string]string, body []byte, headers map[string]string) (*http.Response, error) {
	// Set default headers if none are provided
	if headers == nil {
		headers = map[string]string{
			"Content-Type": "application/json", // Default header
		}
	}

	// Check if token exists in context
	if token, exists := c.Get("token"); exists {
		if tokenString, ok := token.(string); ok {
			headers["X-Auth-Token"] = tokenString
		}
	}

	// Ensure params is not nil, use an empty map if it is
	if params == nil {
		params = make(map[string]string)
	}

	// Construct the full URL with query params
	urlWithParams, err := api.buildURLWithParams(endpoint, params)
	if err != nil {
		return nil, err
	}

	// Create a new request
	req, err := http.NewRequest(method, urlWithParams, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	// Set headers
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// Execute the request
	resp, err := api.Client.Do(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// buildURLWithParams builds the full URL with query params.
func (api *ApiService) buildURLWithParams(endpoint string, params map[string]string) (string, error) {
	baseURL, err := url.Parse(api.BaseURL)
	if err != nil {
		return "", err
	}

	// Join the base URL with the endpoint
	fullURL := baseURL.ResolveReference(&url.URL{Path: endpoint})

	// Add query params to the URL
	queryParams := fullURL.Query()
	for key, value := range params {
		queryParams.Set(key, value)
	}
	queryParams.Set(configs.DefaultParamRequestPlatform, strconv.Itoa(int(configs.PlatformTingX)))
	fullURL.RawQuery = queryParams.Encode()

	return fullURL.String(), nil
}

// DecodeResponse is a helper function to decode response body into a struct.
func DecodeResponse(resp *http.Response, v interface{}) error {
	// Đọc body response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// Giải mã JSON body vào struct v
	err = json.Unmarshal(body, v)
	if err != nil {
		return err
	}

	return nil
}

// Get is a helper function for making GET requests.
func (api *ApiService) Get(c *gin.Context, endpoint string, params map[string]string, body map[string]string, headers map[string]string) (*http.Response, error) {
	bodyData, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("Error marshaling params: %v", err)
	}

	return api.MakeRequest(c, "GET", endpoint, params, bodyData, headers)
}

// Post is a helper function for making POST requests.
func (api *ApiService) Post(c *gin.Context, endpoint string, params map[string]string, body map[string]interface{}, headers map[string]string) (*http.Response, error) {
	bodyData, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("Error marshaling params: %v", err)
	}

	return api.MakeRequest(c, "POST", endpoint, params, bodyData, headers)
}

// Put is a helper function for making PUT requests.
func (api *ApiService) Put(c *gin.Context, endpoint string, params map[string]string, body map[string]interface{}, headers map[string]string) (*http.Response, error) {
	bodyData, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("Error marshaling params: %v", err)
	}

	return api.MakeRequest(c, "PUT", endpoint, params, bodyData, headers)
}

// Delete is a helper function for making DELETE requests.
func (api *ApiService) Delete(c *gin.Context, endpoint string, params map[string]string, body map[string]interface{}, headers map[string]string) (*http.Response, error) {
	bodyData, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("Error marshaling params: %v", err)
	}

	return api.MakeRequest(c, "DELETE", endpoint, params, bodyData, headers)
}
