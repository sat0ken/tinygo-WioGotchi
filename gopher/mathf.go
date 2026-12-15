package gopher

import "math"

// float32 helpers with the semantics of the C library functions the original
// used (fmaxf/fminf ignore a NaN argument). Transcendentals are computed in
// float64 and rounded to float32, like a correctly rounded sinf/expf.

func fmaxf(a, b float32) float32 {
	if a != a {
		return b
	}
	if b != b {
		return a
	}
	if a > b {
		return a
	}
	return b
}

func fminf(a, b float32) float32 {
	if a != a {
		return b
	}
	if b != b {
		return a
	}
	if a < b {
		return a
	}
	return b
}

func fabsf(a float32) float32 { return math.Float32frombits(math.Float32bits(a) &^ (1 << 31)) }

func copysignf(a, sign float32) float32 {
	return math.Float32frombits(math.Float32bits(a)&^(1<<31) | math.Float32bits(sign)&(1<<31))
}

func isfinite(a float32) bool { return !math.IsInf(float64(a), 0) && a == a }

func expf(a float32) float32  { return float32(math.Exp(float64(a))) }
func sinf(a float32) float32  { return float32(math.Sin(float64(a))) }
func cosf(a float32) float32  { return float32(math.Cos(float64(a))) }
func sqrtf(a float32) float32 { return float32(math.Sqrt(float64(a))) }
func ceilf(a float32) float32 { return float32(math.Ceil(float64(a))) }
func floorf(a float32) float32 {
	return float32(math.Floor(float64(a)))
}

// lroundf rounds half away from zero, like C's lroundf.
func lroundf(a float32) int {
	return int(math.Round(float64(a)))
}
