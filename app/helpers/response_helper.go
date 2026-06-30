package helpers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"go-base-api/app/shared/models"

	"github.com/gin-gonic/gin"
)

// ResponseSuccess trả về JSON response thành công
func ResponseSuccess(c *gin.Context, data interface{}, message ...string) {
	defaultMessage := "Success" // Message mặc định
	if len(message) > 0 && message[0] != "" {
		defaultMessage = message[0] // Sử dụng message được truyền nếu có
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": defaultMessage,
		"data":    data,
	})
}

// ResponseHttpSuccess trả về một phản hồi JSON với dữ liệu và thông điệp thành công.
// Nếu tham số đầu vào là http.Response, hàm sẽ đọc body và xử lý như dữ liệu.
func ResponseHttpSuccess(c *gin.Context, data interface{}, message ...string) {
	// Kiểm tra nếu data là http.Response
	if resp, ok := data.(*http.Response); ok {
		// Đọc body của http.Response
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to read response body",
				"data":    nil,
				"code":    http.StatusInternalServerError,
			})
			return
		}

		// Chuyển body thành kiểu dữ liệu cần thiết (JSON)
		var jsonResponse map[string]interface{}
		if err := json.Unmarshal(body, &jsonResponse); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to unmarshal response body",
				"data":    nil,
				"code":    http.StatusInternalServerError,
			})
			return
		}

		if jsonResponse["code"] != 200 {

		}
		// Trả về kết quả đã xử lý
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": getDefaultMessage(message),
			"data":    jsonResponse,
			"code":    http.StatusOK,
		})
		return
	}

	// Nếu data không phải là http.Response, trả về kết quả thông thường
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": getDefaultMessage(message),
		"data":    data,
		"code":    http.StatusOK,
	})
}

// ResponseError trả về JSON response lỗi
// Nếu tham số errors là http.Response, hàm sẽ đọc body và xử lý như dữ liệu lỗi
func ResponseError(c *gin.Context, statusCode int, errors interface{}, message ...string) {
	// Kiểm tra nếu errors là http.Response
	if resp, ok := errors.(*http.Response); ok {
		// Đọc body của http.Response
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to read error response body",
				"errors":  nil,
			})
			return
		}

		// Chuyển body thành kiểu dữ liệu cần thiết (JSON)
		var jsonError interface{}
		if err := json.Unmarshal(body, &jsonError); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to unmarshal error response body",
				"errors":  nil,
			})
			return
		}

		// Trả về kết quả đã xử lý lỗi
		c.JSON(statusCode, gin.H{
			"success": false,
			"message": getDefaultErrorMessage(message),
			"errors":  jsonError,
		})
		return
	}

	var errMsg interface{}
	if err, ok := errors.(error); ok {
		errMsg = err.Error()
	} else {
		errMsg = errors
	}

	// Nếu errors không phải là http.Response, trả về kết quả lỗi thông thường
	c.JSON(statusCode, gin.H{
		"success": false,
		"message": getDefaultErrorMessage(message),
		"errors":  errMsg,
	})
}

// getDefaultMessage giúp lấy thông điệp mặc định hoặc thông điệp từ tham số
func getDefaultMessage(message []string) string {
	if len(message) > 0 && message[0] != "" {
		return message[0]
	}
	return "Success"
}

// getDefaultMessage giúp lấy thông điệp mặc định hoặc thông điệp từ tham số
func getDefaultErrorMessage(message []string) string {
	if len(message) > 0 && message[0] != "" {
		return message[0]
	}
	return "Error"
}

// ResponseToJson Convert http response to json.
func ResponseToJson(c *gin.Context, data *http.Response) map[string]interface{} {
	// Đọc body của http.Response
	defer data.Body.Close()
	body, err := io.ReadAll(data.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to read response body",
			"data":    nil,
		})

		return nil
	}

	// Chuyển body thành kiểu dữ liệu cần thiết (JSON)
	var bodyData map[string]interface{}
	if err := json.Unmarshal(body, &bodyData); err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to unmarshal response body",
			"data":    nil,
		})

		return nil
	}

	return bodyData
}

// ResponseJsonWithPaging Convert http response to json and get pagination.
func ResponseJsonWithPaging(c *gin.Context, data *http.Response) map[string]interface{} {
	bodyData := ResponseToJson(c, data)

	// Trích xuất dữ liệu phân trang từ header
	page := map[string]int{
		"current_page": parseHeaderToInt(data.Header.Get("X-Pagination-Current-Page")),
		"page_count":   parseHeaderToInt(data.Header.Get("X-Pagination-Page-Count")),
		"per_page":     parseHeaderToInt(data.Header.Get("X-Pagination-Per-Page")),
		"total_count":  parseHeaderToInt(data.Header.Get("X-Pagination-Total-Count")),
	}

	// Gộp jsonResponse và page vào một map
	responseData := map[string]interface{}{
		"data": bodyData,
		"page": page,
	}

	return responseData
}

// ResponseJsonWithPagination tạo HTTP response với dữ liệu được phân trang
func ResponseJsonWithPagination(c *gin.Context, data models.PaginationData) {

	// Tính toán số trang
	totalPages := (data.Total + int64(data.PageSize) - 1) / int64(data.PageSize)

	// Tạo đối tượng pagination
	pagination := models.Pagination{
		CurrentPage: data.Page,
		PerPage:     data.PageSize,
		TotalCount:  data.Total,
		PageCount:   totalPages,
	}

	// Tạo response
	response := models.PaginationResponse{
		Data:       data.Data,
		Pagination: pagination,
	}

	// Trả về response
	ResponseHttpSuccess(c, response)
}

// parseHeaderToInt Convert header value to integer.
func parseHeaderToInt(headerValue string) int {
	if headerValue == "" {
		return 0
	}
	value, err := strconv.Atoi(headerValue)
	if err != nil {
		return 0
	}
	return value
}
