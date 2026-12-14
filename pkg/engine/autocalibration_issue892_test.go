package engine

import (
	"testing"

	"github.com/ffuf/ffuf/v2/pkg/ffuf"
	"github.com/ffuf/ffuf/v2/pkg/filter"
)

func TestCalibrateRejectsMissingKeyword(t *testing.T) {
	conf := ffuf.NewConfig(t.Context(), func() {})
	conf.AutoCalibration = true
	conf.AutoCalibrationKeyword = "FUZZ"
	conf.MatcherManager = filter.NewMatcherManager()

	job := NewJob(&conf)
	input := map[string][]byte{
		"FUZZURL":   []byte("https://example.com"),
		"FUZZWORDS": []byte("admin"),
	}

	err := job.Calibrate(input)
	if err == nil {
		t.Fatalf("expected error when AutoCalibrationKeyword is absent from input, got nil")
	}
	if conf.MatcherManager.Calibrated() {
		t.Fatalf("expected MatcherManager not to be marked calibrated on missing keyword")
	}
}
