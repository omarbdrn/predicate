package predicate

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Schema optionally validates field paths, value kinds, and edge types.
type Schema interface {
	FieldKind(path string) (Kind, bool)
	HasEdgeType(edgeType string) bool
}

// Validate checks AST structural validity and, if schema is non-nil, schema conformance.
func Validate(expr Expr, schema Schema) error {
	if expr == nil {
		return fmt.Errorf("predicate: nil expression")
	}
	switch e := expr.(type) {
	case *TrueExpr:
		return nil
	case *AndExpr:
		for i, t := range e.Terms {
			if err := Validate(t, schema); err != nil {
				return fmt.Errorf("and[%d]: %w", i, err)
			}
		}
		return nil
	case *OrExpr:
		for i, t := range e.Terms {
			if err := Validate(t, schema); err != nil {
				return fmt.Errorf("or[%d]: %w", i, err)
			}
		}
		return nil
	case *NotExpr:
		if e.Term == nil {
			return fmt.Errorf("predicate: not requires non-nil term")
		}
		return Validate(e.Term, schema)
	case *ExistsExpr:
		if err := validatePath(e.Path); err != nil {
			return err
		}
		if schema != nil {
			if _, ok := schema.FieldKind(e.Path); !ok {
				return fmt.Errorf("predicate: unknown path %q", e.Path)
			}
		}
		return nil
	case *CmpExpr:
		return validateCmp(e, schema)
	case *HasEdgeExpr:
		if e.Dir != DirOut && e.Dir != DirIn && e.Dir != DirAny {
			return fmt.Errorf("predicate: invalid edge direction %q", e.Dir)
		}
		if strings.TrimSpace(e.EdgeType) == "" {
			return fmt.Errorf("predicate: edge_type must be non-empty")
		}
		if schema != nil && !schema.HasEdgeType(e.EdgeType) {
			return fmt.Errorf("predicate: unknown edge_type %q", e.EdgeType)
		}
		if e.Where != nil {
			// Edge attributes are validated structurally; schema applies to root entity.
			return Validate(e.Where, nil)
		}
		return nil
	default:
		return fmt.Errorf("predicate: unsupported expr type %T", expr)
	}
}

func validatePath(path string) error {
	if path == "" {
		return fmt.Errorf("predicate: empty path")
	}
	for _, seg := range strings.Split(path, ".") {
		if seg == "" {
			return fmt.Errorf("predicate: invalid path %q", path)
		}
	}
	return nil
}

func validateCmp(e *CmpExpr, schema Schema) error {
	if err := validatePath(e.Path); err != nil {
		return err
	}
	if e.Value.Kind() == KindFloat && (math.IsNaN(e.Value.FloatVal()) || math.IsInf(e.Value.FloatVal(), 0)) {
		return fmt.Errorf("predicate: non-finite float on path %q", e.Path)
	}
	switch e.Op {
	case OpEq, OpNe:
		if e.Value.Kind() == KindList || e.Value.Kind() == "" {
			return fmt.Errorf("predicate: op %q requires scalar value", e.Op)
		}
	case OpLt, OpLte, OpGt, OpGte:
		switch e.Value.Kind() {
		case KindInt, KindFloat, KindString, KindTime:
		default:
			return fmt.Errorf("predicate: op %q requires ordered value, got %q", e.Op, e.Value.Kind())
		}
	case OpIn:
		if e.Value.Kind() != KindList {
			return fmt.Errorf("predicate: op %q requires list value", e.Op)
		}
	case OpPrefix:
		if e.Value.Kind() != KindString {
			return fmt.Errorf("predicate: op %q requires string value", e.Op)
		}
	case OpRegex:
		if e.Value.Kind() != KindString {
			return fmt.Errorf("predicate: op %q requires string value", e.Op)
		}
		if _, err := regexp.Compile(e.Value.StringVal()); err != nil {
			return fmt.Errorf("predicate: invalid regex %q: %w", e.Value.StringVal(), err)
		}
	case OpContains:
		if e.Value.Kind() == KindList || e.Value.Kind() == "" {
			return fmt.Errorf("predicate: op %q requires scalar value", e.Op)
		}
	default:
		return fmt.Errorf("predicate: unknown operator %q", e.Op)
	}

	if schema != nil {
		want, ok := schema.FieldKind(e.Path)
		if !ok {
			return fmt.Errorf("predicate: unknown path %q", e.Path)
		}
		if e.Op == OpIn {
			for _, item := range e.Value.ListVal() {
				if !kindsCompatible(want, item.Kind()) {
					return fmt.Errorf("predicate: path %q expects %q, list contains %q", e.Path, want, item.Kind())
				}
			}
		} else if e.Op == OpContains {
			if want != KindList && !kindsCompatible(want, e.Value.Kind()) {
				return fmt.Errorf("predicate: path %q expects %q or list, got %q", e.Path, want, e.Value.Kind())
			}
		} else if e.Value.Kind() != KindNull && !kindsCompatible(want, e.Value.Kind()) {
			return fmt.Errorf("predicate: path %q expects %q, got %q", e.Path, want, e.Value.Kind())
		}
	}
	return nil
}

func kindsCompatible(field, val Kind) bool {
	if field == val {
		return true
	}
	return isNumeric(field) && isNumeric(val)
}
