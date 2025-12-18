package util

import "testing"

func TestClamp32(t *testing.T) {
	tests := []struct {
		x, min, max, want float32
	}{
		{5, 0, 10, 5},   // within range
		{-5, 0, 10, 0},  // below min
		{15, 0, 10, 10}, // above max
		{0, 0, 10, 0},   // at min
		{10, 0, 10, 10}, // at max
	}
	for _, tt := range tests {
		got := Clamp32(tt.x, tt.min, tt.max)
		if got != tt.want {
			t.Errorf("Clamp32(%v, %v, %v) = %v, want %v", tt.x, tt.min, tt.max, got, tt.want)
		}
	}
}

func TestClamp01(t *testing.T) {
	tests := []struct {
		x, want float32
	}{
		{0.5, 0.5},
		{-0.5, 0},
		{1.5, 1},
		{0, 0},
		{1, 1},
	}
	for _, tt := range tests {
		got := Clamp01(tt.x)
		if got != tt.want {
			t.Errorf("Clamp01(%v) = %v, want %v", tt.x, got, tt.want)
		}
	}
}

func TestMinf(t *testing.T) {
	tests := []struct {
		a, b, want float32
	}{
		{1, 2, 1},
		{2, 1, 1},
		{1, 1, 1},
		{-1, 1, -1},
	}
	for _, tt := range tests {
		got := Minf(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("Minf(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestMaxf(t *testing.T) {
	tests := []struct {
		a, b, want float32
	}{
		{1, 2, 2},
		{2, 1, 2},
		{1, 1, 1},
		{-1, 1, 1},
	}
	for _, tt := range tests {
		got := Maxf(tt.a, tt.b)
		if got != tt.want {
			t.Errorf("Maxf(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestAbs(t *testing.T) {
	tests := []struct {
		x, want float32
	}{
		{5, 5},
		{-5, 5},
		{0, 0},
		{-0.5, 0.5},
	}
	for _, tt := range tests {
		got := Abs(tt.x)
		if got != tt.want {
			t.Errorf("Abs(%v) = %v, want %v", tt.x, got, tt.want)
		}
	}
}

