package domain

type PaginationParams struct {
	Page    int    `json:"page"`
	Limit   int    `json:"limit"`
	SortBy  string `json:"sort_by"`
	SortDir string `json:"sort_dir"`
}

type PaginatedResult[T any] struct {
	Data       []T   `json:"data"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
}

func (p *PaginationParams) SetDefaults() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 {
		p.Limit = 10
	}
	if p.Limit > 100 {
		p.Limit = 100
	}
	if p.SortBy == "" {
		p.SortBy = "id"
	}
	if p.SortDir == "" {
		p.SortDir = "DESC"
	}
	if p.SortDir != "ASC" && p.SortDir != "DESC" {
		p.SortDir = "DESC"
	}
}

func (p *PaginationParams) Offset() int {
	return (p.Page - 1) * p.Limit
}

func (p *PaginationParams) TotalPages(total int64) int {
	if p.Limit == 0 {
		return 0
	}
	pages := int(total) / p.Limit
	if int(total)%p.Limit > 0 {
		pages++
	}
	return pages
}

type FilterParams struct {
	Search    string `json:"search"`
	Status    string `json:"status"`
	CreatedAfter  string `json:"created_after"`
	CreatedBefore string `json:"created_before"`
}

type SortParams struct {
	Field string `json:"field"`
	Order string `json:"order"`
}

func (s *SortParams) SetDefaults() {
	if s.Field == "" {
		s.Field = "id"
	}
	if s.Order == "" {
		s.Order = "DESC"
	}
	if s.Order != "ASC" && s.Order != "DESC" {
		s.Order = "DESC"
	}
}
