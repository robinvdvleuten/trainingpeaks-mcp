package api

import (
	"math"
	"strconv"
)

// Helpers for reading fields out of JSON decoded into `any`, for payloads too
// irregular to decode into structs. A value of the wrong type reads as absent.

func asMap(value any) (map[string]any, bool) {
	m, ok := value.(map[string]any)
	return m, ok
}

func asSlice(value any) ([]any, bool) {
	s, ok := value.([]any)
	return s, ok
}

func stringFromAny(value any) string {
	s, _ := value.(string)
	return s
}

func stringPtrFromAny(value any) *string {
	s := stringFromAny(value)
	if s == "" {
		return nil
	}
	return &s
}

func boolPtrFromAny(value any) *bool {
	b, ok := value.(bool)
	if !ok {
		return nil
	}
	return &b
}

// numberFromAny reads a finite number. TrainingPeaks sometimes sends numbers as
// strings, including "NaN", which reads as absent rather than as a value.
func numberFromAny(value any) (float64, bool) {
	var n float64
	switch v := value.(type) {
	case float64:
		n = v
	case string:
		parsed, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, false
		}
		n = parsed
	default:
		return 0, false
	}
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	return n, true
}

func floatPtrFromAny(value any) *float64 {
	n, ok := numberFromAny(value)
	if !ok {
		return nil
	}
	return &n
}

func intPtrFromAny(value any) *int {
	n, ok := numberFromAny(value)
	if !ok {
		return nil
	}
	i := int(n)
	return &i
}
