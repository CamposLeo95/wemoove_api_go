package models
type PaginatedResponse struct {
	Data interface{} `json:"data"`
	Meta Meta			 `json:"meta"`
}

type Meta struct {
	Total int64 `json:"total"`
	Page  int64 `json:"page"`
	Limit int64 `json:"limit"`
	TotalPages int64 `json:"total_pages"`
}