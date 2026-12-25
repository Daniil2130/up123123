package main

import (
	"math"
	"strconv"
	"strings"
)

const ratePlitaPK = 8400.0
const rateBlockFBS = 3200.0

func calculate(item, qty, shiftType string) (int64, bool) {
	item = strings.TrimSpace(item)
	if item == "" {
		return 0, false
	}
	a, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(qty), ",", "."), 64)
	if err != nil || a <= 0 || math.IsInf(a, 0) || math.IsNaN(a) {
		return 0, false
	}
	var rate float64
	switch strings.ToLower(strings.TrimSpace(shiftType)) {
	case "плита пк", "дневная":
		rate = ratePlitaPK
	case "блок фбс", "ночная":
		rate = rateBlockFBS
	default:
		rate = 5000.0
	}
	return int64(math.Round(a * rate)), true
}
