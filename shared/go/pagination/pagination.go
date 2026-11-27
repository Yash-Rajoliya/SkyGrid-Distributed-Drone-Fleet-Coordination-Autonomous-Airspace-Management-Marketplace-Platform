
package pagination

import "fmt"

type Request struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

type Metadata struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

func (r Request) Normalize(
	maxSize int,
) Request {
	if r.Page < 1 {
		r.Page = 1
	}

	if maxSize < 1 {
		maxSize = 100
	}

	if r.PageSize < 1 {
		r.PageSize = 20
	}

	if r.PageSize > maxSize {
		r.PageSize = maxSize
	}

	return r
}

func (r Request) Offset() int64 {
	if r.Page < 1 || r.PageSize < 1 {
		return 0
	}

	return int64(r.Page-1) * int64(r.PageSize)
}

func NewMetadata(
	r Request,
	total int64,
) Metadata {
	pages := 0

	if r.PageSize > 0 && total > 0 {
		pages = int(
			(total + int64(r.PageSize) - 1) /
				int64(r.PageSize),
		)
	}

	return Metadata{
		Page:       r.Page,
		PageSize:   r.PageSize,
		TotalItems: total,
		TotalPages: pages,
	}
}

func (m Metadata) Validate() error {
	if m.Page < 1 ||
		m.PageSize < 1 ||
		m.TotalItems < 0 ||
		m.TotalPages < 0 {
		return fmt.Errorf(
			"invalid pagination metadata",
		)
	}

	return nil
}
