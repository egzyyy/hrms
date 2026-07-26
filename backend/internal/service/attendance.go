package service

import (
	"math"
	"strconv"
	"strings"
)

// HoursBetween returns worked hours between two "HH:MM" times, rounded to one
// decimal. Returns 0 if either side is empty or the range is negative.
func HoursBetween(a, b string) float64 {
	if a == "" || b == "" {
		return 0
	}
	am, aok := minutesOfDay(a)
	bm, bok := minutesOfDay(b)
	if !aok || !bok || bm < am {
		return 0
	}
	return math.Round(float64(bm-am)/60*10) / 10
}

func minutesOfDay(hm string) (int, bool) {
	parts := strings.SplitN(hm, ":", 2)
	if len(parts) != 2 {
		return 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, false
	}
	return h*60 + m, true
}
