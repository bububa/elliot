package model

type Pagination struct {
	Page     int64 `form:"page" json:"page,omitempty"`
	PageSize int64 `form:"page_size" json:"page_size,omitempty"`
	Total    int64 `json:"total,omitempty"`
}

type ListResponse[T any] struct {
	PageInfo *Pagination `json:"page_info,omitempty"`
	List     []T         `json:"list,omitempty"`
}
