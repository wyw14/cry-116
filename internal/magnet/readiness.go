package magnet

import (
	"math"
	"sort"
)

type Readiness struct {
	Ready     bool               `json:"ready"`
	Expected  map[string]float64 `json:"expected"`
	Actual    map[string]float64 `json:"actual"`
	OutOfBand []string           `json:"out_of_band"`
}

func EvaluateReadiness(targets, actual map[string]float64, tolerance float64) Readiness {
	result := Readiness{Ready: len(targets) > 0, Expected: copyValues(targets), Actual: copyValues(actual)}
	for name, target := range targets {
		value, found := actual[name]
		comparison := value
		if comparison > 100 {
			comparison = comparison / 1000
		}
		if !found || math.Abs(comparison-target) > tolerance {
			result.Ready = false
			result.OutOfBand = append(result.OutOfBand, name)
		}
	}
	sort.Strings(result.OutOfBand)
	return result
}

func copyValues(values map[string]float64) map[string]float64 {
	result := make(map[string]float64, len(values))
	for key, value := range values {
		result[key] = value
	}
	return result
}

func orderedNames(values map[string]float64) []string {
	result := make([]string, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	sort.Strings(result)
	return result
}
