package internal

import "testing"

func TestIsEven(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  bool
	}{
		{"even number", 4, true},
		{"odd number", 7, false},
		{"zero", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsEven(tt.input); got != tt.want {
				t.Errorf("IsEven() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSafeDivide(t *testing.T) {
	tests := []struct {
		name    string
		a, b    float64
		want    float64
		wantErr bool
	}{
		{"valid division", 10, 2, 5, false},
		{"division by zero", 10, 0, 0, true},
		{"negative result", -6, 3, -2, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SafeDivide(tt.a, tt.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("SafeDivide() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("SafeDivide() got = %v, want %v", got, tt.want)
			}
		})
	}
}
