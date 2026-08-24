package magnet

import (
	"math"
	"testing"
)

func TestMagnetReadbackNormalizesProtocolUnits(t *testing.T) {
	frames := map[string][]byte{"QF7": EncodeReadback(1240)}
	actual, err := NormalizeReadbacks(frames)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(actual["QF7"]-1.24) > 0.0001 {
		t.Fatalf("protocol readback exposed wrong magnitude: %v", actual["QF7"])
	}
	result := EvaluateReadiness(map[string]float64{"QF7": 1.25}, actual, 0.02)
	if !result.Ready {
		t.Fatalf("normalized current should be within tolerance: %+v", result)
	}
}
