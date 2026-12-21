package predicate

import (
	"math"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Resolver abstracts document lookup so predicate has zero knowledge of entity.
type Resolver interface {
	Lookup(path string) (val Value, exists bool)
	HasEdge(dir Direction, edgeType string, match func(edge Resolver) bool) bool
}

var regexCache sync.Map // map[string]*regexp.Regexp

func compileRegex(pattern string) (*regexp.Regexp, bool) {
	if cached, ok := regexCache.Load(pattern); ok {
		return cached.(*regexp.Regexp), true
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, false
	}
	regexCache.Store(pattern, re)
	return re, true
}

// Eval evaluates expr against r using v0.1 semantics.
func Eval(expr Expr, r Resolver) bool {
	if expr == nil || r == nil {
		return false
	}
	switch e := expr.(type) {
	case *TrueExpr:
		return true
	case *AndExpr:
		for _, t := range e.Terms {
			if !Eval(t, r) {
				return false
			}
		}
		return true
	case *OrExpr:
		for _, t := range e.Terms {
			if Eval(t, r) {
				return true
			}
		}
		return false
	case *NotExpr:
		return !Eval(e.Term, r)
	case *ExistsExpr:
		v, ok := r.Lookup(e.Path)
		return ok && v.Kind() != KindNull
	case *CmpExpr:
		return evalCmp(e, r)
	case *HasEdgeExpr:
		return r.HasEdge(e.Dir, e.EdgeType, func(edge Resolver) bool {
			if e.Where == nil {
				return true
			}
			return Eval(e.Where, edge)
		})
	default:
		return false
	}
}

func evalCmp(e *CmpExpr, r Resolver) bool {
	lhs, ok := r.Lookup(e.Path)
	if !ok {
		return false
	}
	if e.Op == OpEq && e.Value.Kind() == KindNull {
		return lhs.Kind() == KindNull
	}
	if lhs.Kind() == KindNull {
		return false
	}
	if e.Op == OpNe && e.Value.Kind() == KindNull {
		return true
	}

	switch e.Op {
	case OpEq:
		eq, comparable := valuesEqual(lhs, e.Value)
		return comparable && eq
	case OpNe:
		eq, comparable := valuesEqual(lhs, e.Value)
		return comparable && !eq
	case OpLt, OpLte, OpGt, OpGte:
		cmp, comparable := valuesCompare(lhs, e.Value)
		if !comparable {
			return false
		}
		switch e.Op {
		case OpLt:
			return cmp < 0
		case OpLte:
			return cmp <= 0
		case OpGt:
			return cmp > 0
		case OpGte:
			return cmp >= 0
		}
	case OpIn:
		if e.Value.Kind() != KindList {
			return false
		}
		for _, item := range e.Value.ListVal() {
			if eq, ok := valuesEqual(lhs, item); ok && eq {
				return true
			}
		}
		return false
	case OpPrefix:
		if lhs.Kind() != KindString || e.Value.Kind() != KindString {
			return false
		}
		return strings.HasPrefix(lhs.StringVal(), e.Value.StringVal())
	case OpRegex:
		if lhs.Kind() != KindString || e.Value.Kind() != KindString {
			return false
		}
		re, ok := compileRegex(e.Value.StringVal())
		if !ok {
			return false
		}
		return re.MatchString(lhs.StringVal())
	case OpContains:
		if lhs.Kind() == KindString && e.Value.Kind() == KindString {
			return strings.Contains(lhs.StringVal(), e.Value.StringVal())
		}
		if lhs.Kind() == KindList {
			for _, item := range lhs.ListVal() {
				if eq, ok := valuesEqual(item, e.Value); ok && eq {
					return true
				}
			}
		}
		return false
	}
	return false
}

func valuesEqual(a, b Value) (equal bool, comparable bool) {
	if a.Kind() == KindNull || b.Kind() == KindNull {
		return a.Kind() == b.Kind(), true
	}
	if isNumeric(a.Kind()) && isNumeric(b.Kind()) {
		c, ok := compareNumbers(a, b)
		return c == 0, ok
	}
	if a.Kind() != b.Kind() {
		return false, false
	}
	switch a.Kind() {
	case KindBool:
		return a.BoolVal() == b.BoolVal(), true
	case KindString:
		return a.StringVal() == b.StringVal(), true
	case KindTime:
		return a.TimeVal().Equal(b.TimeVal()), true
	default:
		return false, false
	}
}

func valuesCompare(a, b Value) (int, bool) {
	if isNumeric(a.Kind()) && isNumeric(b.Kind()) {
		return compareNumbers(a, b)
	}
	if a.Kind() != b.Kind() {
		return 0, false
	}
	switch a.Kind() {
	case KindString:
		return strings.Compare(a.StringVal(), b.StringVal()), true
	case KindTime:
		at, bt := a.TimeVal(), b.TimeVal()
		if at.Before(bt) {
			return -1, true
		}
		if at.After(bt) {
			return 1, true
		}
		return 0, true
	default:
		return 0, false
	}
}

func isNumeric(k Kind) bool { return k == KindInt || k == KindFloat }

func compareNumbers(a, b Value) (int, bool) {
	if a.Kind() == KindInt && b.Kind() == KindInt {
		switch {
		case a.IntVal() < b.IntVal():
			return -1, true
		case a.IntVal() > b.IntVal():
			return 1, true
		default:
			return 0, true
		}
	}
	af := toFloat(a)
	bf := toFloat(b)
	if math.IsNaN(af) || math.IsNaN(bf) {
		return 0, false
	}
	switch {
	case af < bf:
		return -1, true
	case af > bf:
		return 1, true
	default:
		return 0, true
	}
}

func toFloat(v Value) float64 {
	if v.Kind() == KindInt {
		return float64(v.IntVal())
	}
	return v.FloatVal()
}

// EdgeView is a helper edge entry for MapResolver.
type EdgeView struct {
	Dir   Direction
	Type  string
	Attrs map[string]any
}

// MapResolver is a lightweight in-memory Resolver for maps and tests.
type MapResolver struct {
	Data  map[string]any
	Edges []EdgeView
}

func (m MapResolver) Lookup(path string) (Value, bool) {
	parts := strings.Split(path, ".")
	var cur any = m.Data
	for _, p := range parts {
		mp, ok := cur.(map[string]any)
		if !ok {
			return Value{}, false
		}
		next, exists := mp[p]
		if !exists {
			return Value{}, false
		}
		cur = next
	}
	return anyToValue(cur)
}

func (m MapResolver) HasEdge(dir Direction, edgeType string, match func(edge Resolver) bool) bool {
	for _, e := range m.Edges {
		if e.Type != edgeType {
			continue
		}
		if dir != DirAny && e.Dir != dir {
			continue
		}
		if match(MapResolver{Data: e.Attrs}) {
			return true
		}
	}
	return false
}

func anyToValue(v any) (Value, bool) {
	switch x := v.(type) {
	case nil:
		return Null(), true
	case Value:
		return x, true
	case bool:
		return Bool(x), true
	case int:
		return Int(int64(x)), true
	case int64:
		return Int(x), true
	case float64:
		return Float(x), true
	case string:
		return String(x), true
	case time.Time:
		return Time(x), true
	case []string:
		items := make([]Value, 0, len(x))
		for _, s := range x {
			items = append(items, String(s))
		}
		return List(items...), true
	case []any:
		items := make([]Value, 0, len(x))
		for _, elem := range x {
			if elemVal, ok := anyToValue(elem); ok {
				items = append(items, elemVal)
			}
		}
		return List(items...), true
	default:
		return Value{}, false
	}
}
