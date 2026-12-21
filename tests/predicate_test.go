package predicate_test

import (
	"bytes"
	"math/rand"
	"testing"
	"time"

	"github.com/omarbdrn/predicate"
)

func TestEvalOperatorsAndEdgeCases(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t1 := t0.Add(time.Hour)

	doc := predicate.MapResolver{
		Data: map[string]any{
			"math": map[string]any{
				"value":      int64(7),
				"ratio":      3.5,
				"label":      "prime-seven",
				"null_field": nil,
				"checked_at": t0,
				"active":     true,
				"tags":       []any{"prime", "odd", int64(7)},
			},
		},
		Edges: []predicate.EdgeView{
			{Dir: predicate.DirOut, Type: "doubled_to", Attrs: map[string]any{"factor": int64(2)}},
		},
	}

	cases := []struct {
		name string
		expr predicate.Expr
		want bool
	}{
		{"true", predicate.True(), true},
		{"empty_and", predicate.And(), true},
		{"empty_or", predicate.Or(), false},
		{"eq_int", predicate.Eq("math.value", predicate.Int(7)), true},
		{"eq_int_float_cross", predicate.Eq("math.value", predicate.Float(7.0)), true},
		{"eq_type_mismatch_string", predicate.Eq("math.value", predicate.String("7")), false},
		{"ne_type_mismatch_is_false", predicate.Ne("math.value", predicate.String("7")), false},
		{"ne_int_true", predicate.Ne("math.value", predicate.Int(8)), true},
		{"gt_int", predicate.Gt("math.value", predicate.Int(1)), true},
		{"lte_float", predicate.Lte("math.ratio", predicate.Float(3.5)), true},
		{"lt_time", predicate.Lt("math.checked_at", predicate.Time(t1)), true},
		{"in_match", predicate.In("math.value", predicate.Int(3), predicate.Int(7)), true},
		{"in_miss", predicate.In("math.value", predicate.Int(2), predicate.Int(4)), false},
		{"prefix_match", predicate.Prefix("math.label", "prime-"), true},
		{"prefix_case_sensitive", predicate.Prefix("math.label", "Prime-"), false},
		{"regex_match", predicate.Regex("math.label", `^prime-[a-z]+$`), true},
		{"contains_string_match", predicate.Contains("math.label", predicate.String("seven")), true},
		{"contains_string_miss", predicate.Contains("math.label", predicate.String("eight")), false},
		{"contains_list_str_match", predicate.Contains("math.tags", predicate.String("odd")), true},
		{"contains_list_int_match", predicate.Contains("math.tags", predicate.Int(7)), true},
		{"contains_list_miss", predicate.Contains("math.tags", predicate.String("even")), false},
		{"exists_present", predicate.Exists("math.value"), true},
		{"exists_null_is_false", predicate.Exists("math.null_field"), false},
		{"exists_missing_is_false", predicate.Exists("math.missing"), false},
		{"missing_eq_null_false", predicate.Eq("math.missing", predicate.Null()), false},
		{"missing_ne_false", predicate.Ne("math.missing", predicate.Int(7)), false},
		{"null_eq_null_true", predicate.Eq("math.null_field", predicate.Null()), true},
		{"null_ne_value_false", predicate.Ne("math.null_field", predicate.Int(7)), false},
		{"has_edge_match", predicate.HasEdge(predicate.DirOut, "doubled_to", predicate.Eq("factor", predicate.Int(2))), true},
		{"has_edge_wrong_dir", predicate.HasEdge(predicate.DirIn, "doubled_to", nil), false},
		{"has_edge_any_dir", predicate.HasEdge(predicate.DirAny, "doubled_to", nil), true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := predicate.Validate(tc.expr, nil); err != nil {
				t.Fatalf("Validate failed: %v", err)
			}
			if got := predicate.Eval(tc.expr, doc); got != tc.want {
				t.Fatalf("Eval = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBooleanLawsAndRoundTrip(t *testing.T) {
	atoms := []predicate.Expr{
		predicate.Gt("math.value", predicate.Int(5)),
		predicate.Exists("prime.is_prime"),
		predicate.Eq("math.value", predicate.Int(7)),
		predicate.HasEdge(predicate.DirOut, "doubled_to", nil),
	}
	rng := rand.New(rand.NewSource(42))

	for i := 0; i < 100; i++ {
		doc := predicate.MapResolver{
			Data: map[string]any{
				"math": map[string]any{"value": int64(rng.Intn(12))},
			},
		}
		if rng.Intn(2) == 0 {
			doc.Data["prime"] = map[string]any{"is_prime": true}
		}

		a := atoms[rng.Intn(len(atoms))]
		b := atoms[rng.Intn(len(atoms))]

		// Double negation: !!a == a
		if predicate.Eval(predicate.Not(predicate.Not(a)), doc) != predicate.Eval(a, doc) {
			t.Fatalf("double negation violated")
		}
		// De Morgan: !(a && b) == (!a || !b)
		lhs := predicate.Not(predicate.And(a, b))
		rhs := predicate.Or(predicate.Not(a), predicate.Not(b))
		if predicate.Eval(lhs, doc) != predicate.Eval(rhs, doc) {
			t.Fatalf("De Morgan violated")
		}

		// JSON encode/decode round trip preserves semantics & canonical bytes
		raw1, err := predicate.MarshalJSON(lhs)
		if err != nil {
			t.Fatalf("MarshalJSON: %v", err)
		}
		decoded, err := predicate.UnmarshalJSON(raw1)
		if err != nil {
			t.Fatalf("UnmarshalJSON: %v", err)
		}
		raw2, err := predicate.MarshalJSON(decoded)
		if err != nil {
			t.Fatalf("second MarshalJSON: %v", err)
		}
		if !bytes.Equal(raw1, raw2) {
			t.Fatalf("non-canonical round-trip:\n%s\n%s", raw1, raw2)
		}
		if predicate.Eval(decoded, doc) != predicate.Eval(lhs, doc) {
			t.Fatalf("round-trip changed Eval result")
		}
	}
}

func TestGoldenJSON(t *testing.T) {
	expr := predicate.And(
		predicate.Gt("math.value", predicate.Int(1)),
		predicate.Not(predicate.Exists("prime.is_prime")),
	)
	got, err := predicate.MarshalJSON(expr)
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	want := `{"v":1,"expr":{"op":"and","terms":[{"op":"gt","path":"math.value","val":{"t":"int","v":1}},{"op":"not","term":{"op":"exists","path":"prime.is_prime"}}]}}`
	if string(got) != want {
		t.Fatalf("golden mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}

func BenchmarkEval(b *testing.B) {
	expr := predicate.And(
		predicate.Gt("math.value", predicate.Int(1)),
		predicate.Not(predicate.Exists("prime.is_prime")),
		predicate.Regex("math.label", `^num-[0-9]+$`),
	)
	doc := predicate.MapResolver{
		Data: map[string]any{
			"math": map[string]any{"value": int64(42), "label": "num-42"},
		},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = predicate.Eval(expr, doc)
	}
}
