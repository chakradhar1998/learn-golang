package iteration

import (
	"fmt"
	"testing"
)

func TestRepeat(t *testing.T) {
	repeated := Repeat("a", 5)
	expected := "aaaaa"

	if repeated != expected {
		t.Errorf("expected %q but got %q", expected, repeated)
	}
}

func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("a", 5)
	}
}

// make sure the output format is Output colon  something else the example wont showup when running test as well as in the documentation
func ExampleRepeat() {
	repeated := Repeat("c", 10)
	fmt.Println(repeated)
	// Output: cccccccccc
}
