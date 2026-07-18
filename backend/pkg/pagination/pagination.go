package pagination

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// Params holds the parsed pagination, sorting, and search parameters.
type Params struct {
	Page     int
	PageSize int
	Sort     string
	Order    string
	Search   string
}

// Meta holds pagination metadata returned in API responses.
type Meta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// Parse reads pagination parameters from the Gin context query string.
// Defaults: page=1, page_size=10, sort=created_at, order=desc.
func Parse(c *gin.Context) Params {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")
	search := c.Query("search")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// Normalize order to valid values only.
	if order != "asc" && order != "desc" {
		order = "desc"
	}

	return Params{
		Page:     page,
		PageSize: pageSize,
		Sort:     sort,
		Order:    order,
		Search:   search,
	}
}

// GetOffset calculates the SQL OFFSET value from pagination params.
func GetOffset(p Params) int {
	return (p.Page - 1) * p.PageSize
}

// NewMeta creates a pagination Meta struct from a total count and params.
func NewMeta(total int64, p Params) Meta {
	totalPages := int(total) / p.PageSize
	if int(total)%p.PageSize != 0 {
		totalPages++
	}

	return Meta{
		Page:       p.Page,
		PageSize:   p.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}
}
