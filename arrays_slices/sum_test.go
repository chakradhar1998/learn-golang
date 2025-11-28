package main

import "testing"

func TestSum(t *testing.T) {
	t.Run("Collection of 5 numbers", func(t *testing.T) {
		number := []int{1, 2, 3, 4, 5}
		got := sum(number)
		want := 15
		if got != want {
			t.Errorf("got %d want %d given, %v", got, want, number)
		}
	})

}
