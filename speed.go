package main

import "sort"

func median(v []float64) *float64 {
	if len(v) == 0 {
		return nil
	}
	sort.Float64s(v)
	x := v[len(v)/2]
	if len(v)%2 == 0 {
		x = (x + v[len(v)/2-1]) / 2
	}
	return &x
}
