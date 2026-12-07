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

// OffsetPage represents one slice of results from an offset-based endpoint.
type OffsetPage[T any] struct {
	Data   []T `json:"data"`   // items in the current offset window
	Count  int `json:"count"`  // number of items returned in Data
	Total  int `json:"total"`  // total matching records across all offsets
	Limit  int `json:"limit"`  // maximum items requested per window
	Offset int `json:"offset"` // 0-based starting offset of this window
}

// HasNext reports whether more records exist after the current offset window.
// If op is nil or op.Data is empty, HasNext returns false.
func (op *OffsetPage[T]) HasNext() bool {
	// Stop on a nil or empty page so offsets advance strictly forward.
	if op == nil || len(op.Data) == 0 {
		return false
	}
	// Compare against len(op.Data) so the stop condition matches how iterOffsets advances.
	return op.Offset >= minOffset && (op.Offset+len(op.Data)) < op.Total
}

// iterOffsets returns a lazy [iter.Seq2] sequence that walks an offset-based endpoint starting from startOffset.
// Iteration stops when no more records remain, on an error or when the caller stops ranging.
func iterOffsets[T any](ctx context.Context, startOffset int, fetch func(context.Context, int) (*OffsetPage[T], error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		offset := startOffset
		for {
			// Call the endpoint Do method through fetch so local validation runs.
			page, err := fetch(ctx, offset)
			if err != nil {
				yield(zero, err)
				return
			}
			// Stop on a nil or empty page so offset makes strict forward progress.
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
			// Advance by the number of received items to prevent skipping or repeating records.
			offset += len(page.Data)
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
