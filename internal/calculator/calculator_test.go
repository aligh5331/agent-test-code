package calculator

import (
	"errors"
	"testing"
)

func TestCalc_Add(t *testing.T) {
	c := Calc{}
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{
			name:     "positive numbers",
			a:        2,
			b:        3,
			expected: 5,
		},
		{
			name:     "negative numbers",
			a:        -2,
			b:        -3,
			expected: -5,
		},
		{
			name:     "zero and positive",
			a:        0,
			b:        3,
			expected: 3,
		},
	}

	for _, test := range tests {
		got := c.Add(test.a, test.b)
		if got != test.expected {
			t.Errorf("Add(%v, %v) = %v, expected %v", test.a, test.b, got, test.expected)
		}
	}
}

func TestCalc_Subtract(t *testing.T) {
	c := Calc{}
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{
			name:     "positive subtraction",
			a:        5,
			b:        3,
			expected: 2,
		},
		{
			name:     "negative result",
			a:        3,
			b:        5,
			expected: -2,
		},
		{
			name:     "zero result",
			a:        3,
			b:        3,
			expected: 0,
		},
	}

	for _, test := range tests {
		got := c.Subtract(test.a, test.b)
		if got != test.expected {
			t.Errorf("Subtract(%v, %v) = %v, expected %v", test.a, test.b, got, test.expected)
		}
	}
}

func TestCalc_Multiply(t *testing.T) {
	c := Calc{}
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{
			name:     "positive multiplication",
			a:        3,
			b:        4,
			expected: 12,
		},
		{
			name:     "negative multiplication",
			a:        -3,
			b:        4,
			expected: -12,
		},
		{
			name:     "zero multiplication",
			a:        0,
			b:        5,
			expected: 0,
		},
	}

	for _, test := range tests {
		got := c.Multiply(test.a, test.b)
		if got != test.expected {
			t.Errorf("Multiply(%v, %v) = %v, expected %v", test.a, test.b, got, test.expected)
		}
	}
}

func TestCalc_Divide(t *testing.T) {
	c := Calc{}
	tests := []struct {
		name     string
		a, b     float64
		expected float64
		wantErr  bool
	}{
		{
			name:     "positive division",
			a:        10,
			b:        2,
			expected: 5,
			wantErr:  false,
		},
		{
			name:     "negative division",
			a:        -10,
			b:        2,
			expected: -5,
			wantErr:  false,
		},
		{
			name:     "decimal division",
			a:        7,
			b:        2,
			expected: 3.5,
			wantErr:  false,
		},
		{
			name:    "division by zero",
			a:       10,
			b:       0,
			wantErr: true,
		},
	}

	for _, test := range tests {
		got, err := c.Divide(test.a, test.b)
		if test.wantErr {
			if err == nil {
				t.Errorf("Divide(%v, %v) expected error, got %v", test.a, test.b, got)
			} else if !errors.Is(err, ErrDivisionByZero) {
				t.Errorf("Divide(%v, %v) expected ErrDivisionByZero, got %v", test.a, test.b, err)
			}
		} else {
			if err != nil {
				t.Errorf("Divide(%v, %v) unexpected error: %v", test.a, test.b, err)
			} else if got != test.expected {
				t.Errorf("Divide(%v, %v) = %v, expected %v", test.a, test.b, got, test.expected)
			}
		}
	}
}
