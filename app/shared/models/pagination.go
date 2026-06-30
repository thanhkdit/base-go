package models

// PaginationQuery chứa các tham số phân trang cơ bản
type PaginationQuery struct {
	Page     int `form:"page"`
	PageSize int `form:"page_size"`
}

// Pagination chứa thông tin về trạng thái phân trang
type Pagination struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	TotalCount  int64 `json:"total_count"`
	PageCount   int64 `json:"page_count"`
}

// PaginationResponse là response chuẩn cho API có phân trang
type PaginationResponse struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

// PaginationData struct mới để nhóm các tham số pagination
type PaginationData struct {
	Data     interface{}
	Page     int
	PageSize int
	Total    int64
}
