package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{"zero", 0, 0},
		{"negative", -5, 0},
		{"one", 1, 1},
		{"hundred", 100, 100},
		{"thousand", 1000, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Fatalf("generateRandomElements(%d) length = %d, want %d",
					tt.size, len(got), tt.want)
			}
			for _, v := range got {
				if v <= 0 {
					t.Errorf("generateRandomElements(%d) produced non-positive %d",
						tt.size, v)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"one", []int{5}, 5},
		{"two_asc", []int{1, 2}, 2},
		{"two_desc", []int{2, 1}, 2},
		{"many", []int{3, 1, 4, 1, 5, 9, 2, 6, 5, 3}, 9},
		{"all_same", []int{7, 7, 7}, 7},
		{"max_at_start", []int{100, 1, 2, 3}, 100},
		{"max_at_end", []int{1, 2, 3, 100}, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"one", []int{5}, 5},
		{"small", []int{3, 1, 4}, 4},
		{"exact_chunks", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"not_divisible_tail", []int{1, 2, 3, 4, 5, 6, 7, 8, 100}, 100},
		{"not_divisible_mid", []int{1, 2, 3, 100, 5, 6, 7, 8, 9, 10}, 100},
		{"max_in_last_chunk", []int{
			1, 2, 3, 4, 5, 6, 7, 8,
			1, 2, 3, 4, 5, 6, 7, 8,
			1, 2, 3, 4, 5, 6, 7, 999,
		}, 999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}
