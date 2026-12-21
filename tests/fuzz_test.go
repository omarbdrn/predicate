package predicate_test

import (
	"testing"

	"github.com/omarbdrn/predicate"
)

func FuzzUnmarshalJSON(f *testing.F) {
	f.Add([]byte(`{"v":1,"expr":{"op":"true"}}`))
	f.Add([]byte(`{"v":1,"expr":{"op":"gt","path":"math.value","val":{"t":"int","v":1}}}`))
	f.Add([]byte(`{"v":1,"expr":{"op":"not","term":{"op":"exists","path":"prime.is_prime"}}}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		expr, err := predicate.UnmarshalJSON(data)
		if err != nil {
			return
		}
		if _, err := predicate.MarshalJSON(expr); err != nil {
			t.Fatalf("decoded valid expr failed to re-marshal: %v", err)
		}
	})
}
