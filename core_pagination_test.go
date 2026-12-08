package bharatstock

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestPage_HasNext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		page *Page[int]
		want bool
	}{
		{name: "nil_page", page: nil, want: false},
		{name: "empty_data_with_remaining_pages", page: &Page[int]{Pagination: Pagination{Page: 1, TotalPages: 3}}, want: false},
		{name: "zero_page_number", page: &Page[int]{Data: []int{1}, Pagination: Pagination{Page: 0, TotalPages: 3}}, want: false},
		{name: "negative_page_number", page: &Page[int]{Data: []int{1}, Pagination: Pagination{Page: -1, TotalPages: 3}}, want: false},
		{name: "has_more_pages", page: &Page[int]{Data: []int{1, 2}, Pagination: Pagination{Page: 1, TotalPages: 3}}, want: true},
		{name: "on_last_page", page: &Page[int]{Data: []int{3}, Pagination: Pagination{Page: 3, TotalPages: 3}}, want: false},
		{name: "past_last_page", page: &Page[int]{Data: []int{4}, Pagination: Pagination{Page: 4, TotalPages: 3}}, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.page.HasNext(); got != tc.want {
				t.Errorf("Page.HasNext() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestIterPages(t *testing.T) {
	t.Parallel()

	t.Run("walks_multiple_pages_from_custom_start", func(t *testing.T) {
		t.Parallel()
		var fetched []int
		fetch := func(_ context.Context, page int) (*Page[string], error) {
			fetched = append(fetched, page)
			switch page {
			case 2:
				return &Page[string]{Data: []string{"b1", "b2"}, Pagination: Pagination{Page: 2, TotalPages: 3}}, nil
			case 3:
				return &Page[string]{Data: []string{"c1"}, Pagination: Pagination{Page: 3, TotalPages: 3}}, nil
			default:
				t.Errorf("unexpected page requested: %d", page)
				return nil, errors.New("unexpected page")
			}
		}

		got, err := collectAll(iterPages(t.Context(), 2, fetch))
		if err != nil {
			t.Fatalf("collectAll(iterPages) unexpected error: %v", err)
		}
		want := []string{"b1", "b2", "c1"}
		if !slices.Equal(got, want) {
			t.Errorf("iterPages items = %v, want %v", got, want)
		}
		if wantFetched := []int{2, 3}; !slices.Equal(fetched, wantFetched) {
			t.Errorf("iterPages fetched pages = %v, want %v", fetched, wantFetched)
		}
	})

	t.Run("stops_on_early_break_without_extra_fetch", func(t *testing.T) {
		t.Parallel()
		calls := 0
		fetch := func(_ context.Context, page int) (*Page[int], error) {
			calls++
			return &Page[int]{Data: []int{10, 20, 30}, Pagination: Pagination{Page: page, TotalPages: 5}}, nil
		}

		var got []int
		for item, err := range iterPages(t.Context(), 1, fetch) {
			if err != nil {
				t.Fatalf("iterPages unexpected error: %v", err)
			}
			got = append(got, item)
			if len(got) == 2 {
				break
			}
		}

		if want := []int{10, 20}; !slices.Equal(got, want) {
			t.Errorf("iterPages early-break items = %v, want %v", got, want)
		}
		if calls != 1 {
			t.Errorf("iterPages fetch calls = %d, want 1", calls)
		}
	})

	t.Run("stops_on_nil_or_empty_page", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name string
			resp *Page[int]
		}{
			{name: "nil_page", resp: nil},
			{name: "empty_page", resp: &Page[int]{Pagination: Pagination{Page: 1, TotalPages: 4}}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				calls := 0
				fetch := func(_ context.Context, _ int) (*Page[int], error) {
					calls++
					return tc.resp, nil
				}
				got, err := collectAll(iterPages(t.Context(), 1, fetch))
				if err != nil {
					t.Fatalf("collectAll(iterPages) unexpected error: %v", err)
				}
				if len(got) != 0 {
					t.Errorf("iterPages items = %v, want empty", got)
				}
				if calls != 1 {
					t.Errorf("iterPages fetch calls = %d, want 1", calls)
				}
			})
		}
	})

	t.Run("yields_mid_iteration_error_and_stops", func(t *testing.T) {
		t.Parallel()
		wantErr := errors.New("boom")
		calls := 0
		fetch := func(_ context.Context, page int) (*Page[int], error) {
			calls++
			if page == 1 {
				return &Page[int]{Data: []int{1, 2}, Pagination: Pagination{Page: 1, TotalPages: 3}}, nil
			}
			return nil, wantErr
		}

		var gotItems []int
		var gotErr error
		for item, err := range iterPages(t.Context(), 1, fetch) {
			if err != nil {
				gotErr = err
				break
			}
			gotItems = append(gotItems, item)
		}
		if !slices.Equal(gotItems, []int{1, 2}) {
			t.Errorf("iterPages items before error = %v, want [1 2]", gotItems)
		}
		if !errors.Is(gotErr, wantErr) {
			t.Errorf("iterPages error = %v, want %v", gotErr, wantErr)
		}
		if calls != 2 {
			t.Errorf("iterPages fetch calls = %d, want 2", calls)
		}
	})
}

func TestOffsetPage_HasNext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		page *OffsetPage[int]
		want bool
	}{
		{name: "nil_page", page: nil, want: false},
		{name: "empty_data_with_remaining_total", page: &OffsetPage[int]{Offset: 0, Total: 10}, want: false},
		{name: "negative_offset", page: &OffsetPage[int]{Data: []int{1}, Offset: -1, Total: 10}, want: false},
		{name: "more_items_remain", page: &OffsetPage[int]{Data: []int{1, 2}, Offset: 0, Total: 5}, want: true},
		{name: "exact_end", page: &OffsetPage[int]{Data: []int{4, 5}, Offset: 3, Total: 5}, want: false},
		{name: "past_total", page: &OffsetPage[int]{Data: []int{4, 5}, Offset: 4, Total: 5}, want: false},
		{name: "uses_len_data_not_count", page: &OffsetPage[int]{Data: []int{1, 2}, Count: 10, Offset: 0, Total: 3}, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.page.HasNext(); got != tc.want {
				t.Errorf("OffsetPage.HasNext() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestIterOffsets(t *testing.T) {
	t.Parallel()

	t.Run("advances_by_received_item_count", func(t *testing.T) {
		t.Parallel()
		var offsets []int
		fetch := func(_ context.Context, offset int) (*OffsetPage[string], error) {
			offsets = append(offsets, offset)
			switch offset {
			case 5:
				// Short page: Limit=3, but only 2 items returned. Next offset must be 7.
				return &OffsetPage[string]{Data: []string{"a", "b"}, Count: 2, Limit: 3, Offset: 5, Total: 9}, nil
			case 7:
				return &OffsetPage[string]{Data: []string{"c", "d"}, Count: 2, Limit: 3, Offset: 7, Total: 9}, nil
			default:
				t.Errorf("unexpected offset requested: %d", offset)
				return nil, errors.New("unexpected offset")
			}
		}

		got, err := collectAll(iterOffsets(t.Context(), 5, fetch))
		if err != nil {
			t.Fatalf("collectAll(iterOffsets) unexpected error: %v", err)
		}
		if want := []string{"a", "b", "c", "d"}; !slices.Equal(got, want) {
			t.Errorf("iterOffsets items = %v, want %v", got, want)
		}
		if wantOffsets := []int{5, 7}; !slices.Equal(offsets, wantOffsets) {
			t.Errorf("iterOffsets fetched offsets = %v, want %v", offsets, wantOffsets)
		}
	})

	t.Run("stops_on_early_break", func(t *testing.T) {
		t.Parallel()
		calls := 0
		fetch := func(_ context.Context, offset int) (*OffsetPage[int], error) {
			calls++
			return &OffsetPage[int]{Data: []int{1, 2, 3}, Offset: offset, Total: 100}, nil
		}

		var got []int
		for item, err := range iterOffsets(t.Context(), 0, fetch) {
			if err != nil {
				t.Fatalf("iterOffsets unexpected error: %v", err)
			}
			got = append(got, item)
			if len(got) == 1 {
				break
			}
		}
		if !slices.Equal(got, []int{1}) {
			t.Errorf("iterOffsets items = %v, want [1]", got)
		}
		if calls != 1 {
			t.Errorf("iterOffsets fetch calls = %d, want 1", calls)
		}
	})

	t.Run("stops_on_empty_second_page", func(t *testing.T) {
		t.Parallel()
		calls := 0
		fetch := func(_ context.Context, offset int) (*OffsetPage[int], error) {
			calls++
			if offset == 0 {
				return &OffsetPage[int]{Data: []int{1, 2}, Offset: 0, Total: 10}, nil
			}
			return &OffsetPage[int]{Data: nil, Offset: offset, Total: 10}, nil
		}

		got, err := collectAll(iterOffsets(t.Context(), 0, fetch))
		if err != nil {
			t.Fatalf("collectAll(iterOffsets) unexpected error: %v", err)
		}
		if !slices.Equal(got, []int{1, 2}) {
			t.Errorf("iterOffsets items = %v, want [1 2]", got)
		}
		if calls != 2 {
			t.Errorf("iterOffsets fetch calls = %d, want 2", calls)
		}
	})
}

func TestCollectAll(t *testing.T) {
	t.Parallel()

	t.Run("nil_iterator", func(t *testing.T) {
		t.Parallel()
		got, err := collectAll[int](nil)
		if !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("collectAll(nil) err = %v, want ErrInvalidArgument", err)
		}
		if got != nil {
			t.Errorf("collectAll(nil) items = %v, want nil", got)
		}
	})

	t.Run("discards_partial_results_on_error", func(t *testing.T) {
		t.Parallel()
		wantErr := errors.New("stream broken")
		seq := func(yield func(int, error) bool) {
			if !yield(1, nil) {
				return
			}
			yield(0, wantErr)
		}

		got, err := collectAll(seq)
		if !errors.Is(err, wantErr) {
			t.Fatalf("collectAll() err = %v, want %v", err, wantErr)
		}
		if got != nil {
			t.Errorf("collectAll() items = %v, want nil on error", got)
		}
	})
}
