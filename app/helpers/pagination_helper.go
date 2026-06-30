package helpers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strconv"
)

type Pagination struct {
	Total       int64 `json:"total"`
	Page        int   `json:"page"`
	PerPage     int   `json:"per_page"`
	PageCount    int   `json:"page_count"`
}

type PagedResult struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

func GetPagination(c *gin.Context) (page, perPage int, hasPagination bool) {
	_, hasPage := c.GetQuery("page")
	_, hasPerPage := c.GetQuery("perPage")

	hasPagination = hasPage || hasPerPage

	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ = strconv.Atoi(c.DefaultQuery("perPage", "10"))

	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 10
	}

	return
}

func Paginate(page, perPage int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page <= 0 {
			page = 1
		}
		if perPage <= 0 {
			perPage = 10
		}

		offset := (page - 1) * perPage
		return db.Offset(offset).Limit(perPage)
	}
}

// GetOffset tính offset cho database query
func GetOffset(page, pageSize int) int {
	return (page - 1) * pageSize
}


