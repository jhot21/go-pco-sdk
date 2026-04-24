package services

import (
	"fmt"
	"testing"
)

func TestPaginate_SinglePage(t *testing.T) {
	calls := 0
	items, err := paginate(func(offset, perPage int) ([]int, int, error) {
		calls++
		return []int{1, 2, 3}, 3, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 1 {
		t.Errorf("fetch called %d times, want 1", calls)
	}
	if len(items) != 3 {
		t.Errorf("len(items) = %d, want 3", len(items))
	}
	if items[0] != 1 || items[2] != 3 {
		t.Errorf("unexpected items: %v", items)
	}
}

func TestPaginate_MultiPage(t *testing.T) {
	calls := 0
	items, err := paginate(func(offset, perPage int) ([]int, int, error) {
		calls++
		if offset == 0 {
			return []int{1, 2}, 4, nil
		}
		return []int{3, 4}, 4, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 2 {
		t.Errorf("fetch called %d times, want 2", calls)
	}
	if len(items) != 4 {
		t.Errorf("len(items) = %d, want 4", len(items))
	}
}

func TestPaginate_EmptyResult(t *testing.T) {
	calls := 0
	items, err := paginate(func(offset, perPage int) ([]int, int, error) {
		calls++
		return []int{}, 0, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 1 {
		t.Errorf("fetch called %d times, want 1", calls)
	}
	if len(items) != 0 {
		t.Errorf("len(items) = %d, want 0", len(items))
	}
}

func TestPaginate_ErrorOnFirstPage(t *testing.T) {
	_, err := paginate(func(offset, perPage int) ([]int, int, error) {
		return nil, 0, fmt.Errorf("api error")
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestPaginate_ErrorOnSecondPage(t *testing.T) {
	calls := 0
	_, err := paginate(func(offset, perPage int) ([]int, int, error) {
		calls++
		if calls == 1 {
			return []int{1, 2}, 4, nil
		}
		return nil, 0, fmt.Errorf("page 2 error")
	})
	if err == nil {
		t.Fatal("expected error on second page, got nil")
	}
}
