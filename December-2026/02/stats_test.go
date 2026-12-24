package stats

import (
	"testing"
	"errors"
)

func TestStats(t *testing.T) {
	tests := []struct {
		name string
		scores []int
		wantAvg float64
		wantMax int
	}{
		{"ปกติ1", []int{50, 70, 90}, 70, 90},
		{"ปกติ2", []int{10, 20, 30}, 20, 30},
		{"ปกติ3", []int{-1, -2, -3}, -2, -1},
		{"ปกติ4", []int{-10, 10, 30}, 10, 30},
		{"เฉลี่ยมีทศนิยม", []int{1, 2}, 1.5, 2},
		{"มีตัวเดียว", []int{1}, 1, 1},
	}

	for _, tt := range tests {
		avg, max, err := Stats(tt.scores)

		if err != nil {
			t.Errorf("ไม่ควรมี error : %v", err)			
		}

		if avg != tt.wantAvg {
			t.Errorf("Stats(%s) = %v wantAvg %v",tt.name, avg ,tt.wantAvg)
		}

		if max != tt.wantMax {
			t.Errorf("Stats(%s) = %v wantMax %v",tt.name, max ,tt.wantMax)
		}
	}

	if _, _, err := Stats([]int{}); !errors.Is(err, ErrEmpty) {
		t.Errorf("error : %v", err)
	}
}
