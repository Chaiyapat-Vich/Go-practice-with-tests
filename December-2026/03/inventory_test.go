package inventory

import (
	"errors"
	"testing"
)

func TestInventory(t *testing.T) {
	tests := []struct {
		name    string
		start   int
		remove  int
		wantErr error
		want    int
	}{
		{"เอาออกบางส่วน01", 3, 1, nil, 2},
		{"เอาออกบางส่วน02", 4, 2, nil, 2},
		{"เอาออกจนหมด", 4, 4, nil, 0},
		{"เอาออกเกิน", 1, 4, ErrNotEnough, 1},
		{"qty เป็นศูนย์", 3, 0, ErrInvalidQty, 3},
		{"qty ติดลบ", 3, -1, ErrInvalidQty, 3},
	}

	for _, tt := range tests {
		inv := NewInventory()
		inv.Add("ปากกา", tt.start)

		if err := inv.Remove("ปากกา", tt.remove); !errors.Is(err, tt.wantErr) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.wantErr)
		}

		if value := inv.Count("ปากกา"); value != tt.want {
			t.Errorf("%v :expect value is %v but %v ", tt.name, tt.want, value)
		}
	}
	
	invEmp := NewInventory()

	if err := invEmp.Remove("ปากกา", 1); !errors.Is(err, ErrNotFound) {
		t.Error("This Empty inv must Error ")
	}

}
