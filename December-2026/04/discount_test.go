package discount

import (
	"errors"
	"testing"
)

func TestFinalPrice(t *testing.T) {
	tests := []struct {
		name    string
		total   int
		d       Discounter
		want    int
		wantErr error
	}{
		{"ลด 10%", 10000, Percent{Rate: 10}, 9000, nil},
		{"ลด 0%", 10000, Percent{Rate: 0}, 10000, nil},
		{"ลด 100%", 10000, Percent{Rate: 100}, 0, nil},
		{"ลด -10%", 10000, Percent{Rate: -10}, 0, ErrNegativeDiscount},
		{"ลด 101%", 10000, Percent{Rate: 101}, 0, ErrDiscountTooHigh},
		{"ราคาติดลบ %", -1, Percent{Rate: 5}, 0, ErrInvalidTotal},
		
		{"ลด 1000", 10000, Fixed{Amount: 1000}, 9000, nil},
		{"ลด 0", 10000, Fixed{Amount: 0}, 10000, nil},
		{"ลด เท่าราคา", 10000, Fixed{Amount: 10000}, 0, nil},
		{"ลด -1000", 10000, Fixed{Amount: -1000}, 0, ErrNegativeDiscount},
		{"ลดเกินราคา 1 สตางค์", 10000, Fixed{Amount: 10001}, 0, ErrDiscountTooHigh},
		{"ราคาติดลบ", -1, Fixed{Amount: 5}, 0, ErrInvalidTotal},

		{"ไม่มีส่วนลด", 10000, nil, 10000, nil},
		{"ราคาเป็น 0", 0, nil, 0 , ErrInvalidTotal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T)  {
			final ,err := FinalPrice(tt.total, tt.d)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expect error: %v but error is %v ", tt.wantErr, err)
			}

			if final != tt.want {
				t.Errorf("expect %v but final is %v ", tt.want, final)
				return
			}
		})
	}
}
