package bharatstock

import (
	"context"
	"fmt"
	"iter"
)

// Shared defaults and minimum bounds for page-based and offset-based endpoints.
const (
	defaultPage   = 1
	minPage       = 1
	defaultOffset = 0
	minOffset     = 0
)

// Pagination holds page metadata returned with page-based list responses.
type Pagination struct {
	Page       int `json:"page"`        // current 1-based page number
	PageSize   int `json:"page_size"`   // maximum items requested per page
	TotalItems int `json:"total_items"` // total matching items across all pages
	TotalPages int `json:"total_pages"` // total number of pages
}

// Page represents one page of results from a page-based endpoint.
type Page[T any] struct {
	Data       []T        `json:"data"`       // items on the current page
	Pagination Pagination `json:"pagination"` // pagination metadata for the response
}

// HasNext reports whether one or more pages follow this page.
// If p is nil or p.Data is empty, HasNext returns false.
func (p *Page[T]) HasNext() bool {
	// Stop on a nil or empty page to prevent infinite loops on inconsistent metadata.
	if p == nil || len(p.Data) == 0 {
		return false
	}
	// Require a valid page number less than Pagination.TotalPages.
	return p.Pagination.Page >= minPage && p.Pagination.Page < p.Pagination.TotalPages
}

// iterPages returns a lazy [iter.Seq2] sequence that walks a page-based endpoint starting from startPage.
// Iteration stops after the last page, on an error or when the caller stops ranging.
func iterPages[T any](ctx context.Context, startPage int, fetch func(context.Context, int) (*Page[T], error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		for pageNum := startPage; ; pageNum++ {
			// Call the endpoint Do method through fetch so local validation runs.
			page, err := fetch(ctx, pageNum)
			if err != nil {
				yield(zero, err)
				return
			}
			if page == nil || len(page.Data) == 0 {
				return
			}
			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}
			if !page.HasNext() {
				return
			}
		}
	}
}

// collectAll reads all items from seq into one slice.
// If seq is nil, collectAll returns an error that wraps [ErrInvalidArgument].
// If an error occurs while ranging, collectAll discards partial results and returns nil and the error.
func collectAll[T any](seq iter.Seq2[T, error]) ([]T, error) {
	if seq == nil {
		return nil, fmt.Errorf("%w: iterator must not be nil", ErrInvalidArgument)
	}
	var items []T
	for item, err := range seq {
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
