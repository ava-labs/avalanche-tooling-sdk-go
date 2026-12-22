package utils

import "testing"

func TestTrimHexa(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"0x1234", "1234"},
		{"0X1234", "1234"},
		{"1234", "1234"},
		{"0x0X1234", "0X1234"},
		{"0X0x1234", "0x1234"},
	}
	for _, tt := range tests {
		if got := TrimHexa(tt.in); got != tt.want {
			t.Errorf("TrimHexa(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
