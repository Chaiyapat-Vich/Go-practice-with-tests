package grade

import "testing"

func TestGrade(t *testing.T) {
	tests := []struct {
		score int
		want string
	}{
		{100, "A"},{80, "A"},{79, "B"},{70, "B"},{69,"C"},{60,"C"},{59,"D"},{50,"D"},{49, "F"},{0,"F"},
	}
	for _, tt := range tests {
		got, err := GradeVer01(tt.score)
		if err != nil {
			t.Errorf("Grade(%d) = %q, want %q", tt.score, got, tt.want)
		}
		if got != tt.want {
			t.Errorf("Grade(%d) = %q, want %q", tt.score, got, tt.want)
		}
	}

	for _, bad := range []int{-1, 101} {
		if _, err := GradeVer01(bad); err == nil {
			t.Errorf("Grade(%d) ต้องได้ error", bad)
		}
	}
}