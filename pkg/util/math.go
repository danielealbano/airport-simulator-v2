// Package util provides shared utility functions.
package util

// Clamp32 constrains x to the range [min, max].
func Clamp32(x, min, max float32) float32 {
	if x < min {
		return min
	}
	if x > max {
		return max
	}
	return x
}

// Clamp01 constrains x to the range [0, 1].
func Clamp01(x float32) float32 {
	return Clamp32(x, 0, 1)
}

// Minf returns the smaller of two float32 values.
func Minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

// Maxf returns the larger of two float32 values.
func Maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

// Abs returns the absolute value of x.
func Abs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

