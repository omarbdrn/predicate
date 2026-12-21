package predicate_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/omarbdrn/predicate"
)

type toySchema struct {
	fields map[string]predicate.Kind
	edges  map[string]bool
}

func (s toySchema) FieldKind(path string) (predicate.Kind, bool) {
	k, ok := s.fields[path]
	return k, ok
}

func (s toySchema) HasEdgeType(edgeType string) bool {
	return s.edges[edgeType]
}

func TestValidateErrorsAndSchema(t *testing.T) {
	schema := toySchema{
		fields: map[string]predicate.Kind{
			"math.value":     predicate.KindInt,
			"math.label":     predicate.KindString,
			"prime.is_prime": predicate.KindBool,
		},
		edges: map[string]bool{"doubled_to": true},
	}

	cases := []struct {
		name    string
		expr    predicate.Expr
		schema  predicate.Schema
		wantErr bool
	}{
		{"nil_expr", nil, nil, true},
		{"not_nil_term", predicate.Not(nil), nil, true},
		{"empty_path", predicate.Exists(""), nil, true},
		{"leading_dot", predicate.Exists(".a"), nil, true},
		{"double_dot", predicate.Exists("a..b"), nil, true},
		{"bad_regex", predicate.Regex("math.label", "[unclosed"), nil, true},
		{"nan_float", predicate.Eq("math.value", predicate.Float(math.NaN())), nil, true},
		{"inf_float", predicate.Gt("math.value", predicate.Float(math.Inf(1))), nil, true},
		{"ordered_on_bool", predicate.Lt("prime.is_prime", predicate.Bool(true)), nil, true},
		{"prefix_on_int", &predicate.CmpExpr{Path: "math.label", Op: predicate.OpPrefix, Value: predicate.Int(1)}, nil, true},
		{"in_non_list", &predicate.CmpExpr{Path: "math.value", Op: predicate.OpIn, Value: predicate.Int(1)}, nil, true},
		{"eq_list", predicate.Eq("math.value", predicate.List(predicate.Int(1))), nil, true},
		{"unknown_op", &predicate.CmpExpr{Path: "math.value", Op: "bogus", Value: predicate.Int(1)}, nil, true},
		{"bad_edge_dir", predicate.HasEdge("sideways", "doubled_to", nil), nil, true},
		{"empty_edge_type", predicate.HasEdge(predicate.DirOut, "  ", nil), nil, true},

		// With schema
		{"schema_valid_int_float", predicate.Gt("math.value", predicate.Float(1.5)), schema, false},
		{"schema_valid_edge", predicate.HasEdge(predicate.DirOut, "doubled_to", predicate.Eq("factor", predicate.Int(2))), schema, false},
		{"schema_unknown_path", predicate.Exists("math.nope"), schema, true},
		{"schema_unknown_edge", predicate.HasEdge(predicate.DirOut, "unknown_edge", nil), schema, true},
		{"schema_type_mismatch", predicate.Eq("math.value", predicate.String("7")), schema, true},
		{"schema_in_mismatch", predicate.In("math.value", predicate.Int(1), predicate.String("2")), schema, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := predicate.Validate(tc.expr, tc.schema)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestWalk(t *testing.T) {
	expr := predicate.And(
		predicate.Or(predicate.True(), predicate.Exists("math.value")),
		predicate.Not(predicate.HasEdge(predicate.DirOut, "doubled_to", predicate.Eq("factor", predicate.Int(2)))),
	)

	var count int
	if err := predicate.Walk(expr, func(e predicate.Expr) error {
		count++
		return nil
	}); err != nil {
		t.Fatalf("Walk failed: %v", err)
	}
	// And, Or, True, Exists, Not, HasEdge, Eq = 7 nodes
	if count != 7 {
		t.Fatalf("visited %d nodes, want 7", count)
	}

	stop := errors.New("stop")
	visited := 0
	err := predicate.Walk(expr, func(e predicate.Expr) error {
		visited++
		if visited == 3 {
			return stop
		}
		return nil
	})
	if !errors.Is(err, stop) || visited != 3 {
		t.Fatalf("early stop failed: err=%v visited=%d", err, visited)
	}
}

func TestCodecAllTypesAndErrors(t *testing.T) {
	ts := time.Date(2026, 11, 21, 12, 30, 0, 123456789, time.UTC)
	full := predicate.And(
		predicate.True(),
		predicate.Eq("a.null", predicate.Null()),
		predicate.Eq("a.bool", predicate.Bool(true)),
		predicate.Eq("a.int", predicate.Int(-42)),
		predicate.Gte("a.float", predicate.Float(3.14)),
		predicate.Prefix("a.str", "hi"),
		predicate.Contains("a.list", predicate.String("two")),
		predicate.Lt("a.time", predicate.Time(ts)),
		predicate.In("a.list", predicate.Int(1), predicate.String("two")),
		predicate.HasEdge(predicate.DirAny, "doubled_to", predicate.Eq("k", predicate.Bool(false))),
	)

	raw, err := predicate.MarshalJSON(full)
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	got, err := predicate.UnmarshalJSON(raw)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	raw2, err := predicate.MarshalJSON(got)
	if err != nil || string(raw) != string(raw2) {
		t.Fatalf("round-trip mismatch:\n%s\n%s", raw, raw2)
	}

	// Build an expression exceeding maxDecodeDepth (64)
	deep := `{"op":"true"}`
	for i := 0; i < 70; i++ {
		deep = `{"op":"not","term":` + deep + `}`
	}

	badInputs := []string{
		`{"v":2,"expr":{"op":"true"}}`,
		`{"v":1,"expr":{"op":"true"}} trailing`,
		`{"v":1,"unknown":1,"expr":{"op":"true"}}`,
		`{"v":1}`,
		`{"v":1,"expr":{"op":"bogus"}}`,
		`{"v":1,"expr":{"op":"not"}}`,
		`{"v":1,"expr":{"op":"eq","path":"a.b"}}`,
		`{"v":1,"expr":{"op":"eq","path":"a.b","val":{"t":"time","v":"not-a-time"}}}`,
		`{"v":1,"expr":{"op":"eq","path":"a.b","val":{"t":"unknown","v":1}}}`,
		`{"v":1,"expr":` + deep + `}`,
	}
	for i, in := range badInputs {
		if _, err := predicate.UnmarshalJSON([]byte(in)); err == nil {
			t.Fatalf("case %d (%s): expected error, got nil", i, strings.TrimSpace(in))
		}
	}
}
