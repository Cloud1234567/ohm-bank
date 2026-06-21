package money_test

import (
	"testing"

	"github.com/Cloud1234567/ohm-bank/internal/money"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		a, b money.Money
		want money.Money
	}{
		{"basic", 100, 50, 150},
		{"with negative", 100, -150, -50},
		{"identity", 100, 0, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.Add(tt.b); got != tt.want {
				t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestSub(t *testing.T) {
	tests := []struct {
		name string
		a, b money.Money
		want money.Money
	}{
		{"basic", 100, 50, 50},
		{"with negative", 100, -150, 250},
		{"identity", 100, 0, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.Sub(tt.b); got != tt.want {
				t.Errorf("Sub(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestIsZero(t *testing.T) {
	tests := []struct {
		name string
		m    money.Money
		want bool
	}{
		{"zero", 0, true},
		{"non-zero", 100, false},
		{"negative", -100, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.m.IsZero(); got != tt.want {
				t.Errorf("IsZero(%d) = %v, want %v", tt.m, got, tt.want)
			}
		})
	}
}

func TestIsNegative(t *testing.T) {
	tests := []struct {
		name string
		m    money.Money
		want bool
	}{
		{"negative", -100, true},
		{"zero", 0, false},
		{"positive", 100, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.m.IsNegative(); got != tt.want {
				t.Errorf("IsNegative(%d) = %v, want %v", tt.m, got, tt.want)
			}
		})
	}
}
