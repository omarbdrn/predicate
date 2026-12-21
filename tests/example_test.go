package predicate_test

import (
	"fmt"

	"github.com/omarbdrn/predicate"
)

func ExampleEval() {
	// Toy domain: select numbers greater than 1 that haven't been checked for primality yet.
	cond := predicate.And(
		predicate.Gt("math.value", predicate.Int(1)),
		predicate.Not(predicate.Exists("prime.is_prime")),
	)

	seven := predicate.MapResolver{
		Data: map[string]any{
			"math": map[string]any{"value": int64(7)},
		},
	}

	fmt.Println(predicate.Eval(cond, seven))
	// Output: true
}
