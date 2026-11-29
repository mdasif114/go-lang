package main

import "testing"

func TestGreet(t *testing.T) {
	if got, want := Greet("Go"), "Hello, Go!"; got != want {
		t.Errorf("Greet(\"Go\") = %q, want %q", got, want)
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		name    string
		numbers []int
		want    int
	}{
		{name: "no numbers", want: 0},
		{name: "positive numbers", numbers: []int{1, 2, 3}, want: 6},
		{name: "mixed numbers", numbers: []int{-2, 5, -1}, want: 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Sum(test.numbers...); got != test.want {
				t.Errorf("Sum(%v) = %d, want %d", test.numbers, got, test.want)
			}
		})
	}
}

func TestIsEven(t *testing.T) {
	tests := []struct {
		number int
		want   bool
	}{
		{number: 0, want: true},
		{number: 4, want: true},
		{number: -3, want: false},
	}

	for _, test := range tests {
		if got := IsEven(test.number); got != test.want {
			t.Errorf("IsEven(%d) = %t, want %t", test.number, got, test.want)
		}
	}
}
