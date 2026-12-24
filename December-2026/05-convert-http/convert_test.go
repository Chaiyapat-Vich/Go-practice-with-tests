package convert

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"encoding/json"
)

func TestConvert(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/convert?c=100", nil)
	w := httptest.NewRecorder()

	Convert(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var got Result
	err := json.NewDecoder(w.Body).Decode(&got)
	
	if err != nil {
		t.Fatalf("อ่าน JSON ไม่ได้: %v", err)
	}

	want := Result{Celsius: 100, Fahrenheit: 212}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	
}

func TestConvertStatus(t *testing.T) {
	tests := []struct {
		name string
		url string
		wantStatus int
	}{
		{"ปกติ", "/convert?c=100", http.StatusOK},
		{"Abs zero", "/convert?c=-273", http.StatusOK},
		{"ติดลบเกิน Abs zero", "/convert?c=-274", http.StatusBadRequest},
		{"ค่าผิดประเภท", "/convert?c=Notnumber", http.StatusBadRequest},
		{"ไม่ส่งค่า", "/convert", http.StatusBadRequest},
	}

	 for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tt.url, nil)
			w := httptest.NewRecorder()

			Convert(w, r)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	 }
}
