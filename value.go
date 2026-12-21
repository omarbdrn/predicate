package predicate

import (
	"encoding/json"
	"fmt"
	"math"
	"time"
)

// Kind identifies the concrete type stored in a Value.
type Kind string

const (
	KindNull   Kind = "null"
	KindBool   Kind = "bool"
	KindInt    Kind = "int"
	KindFloat  Kind = "float"
	KindString Kind = "string"
	KindTime   Kind = "time"
	KindList   Kind = "list"
)

// Value is a strongly typed predicate literal.
type Value struct {
	kind Kind
	b    bool
	i    int64
	f    float64
	s    string
	t    time.Time
	list []Value
}

func Null() Value            { return Value{kind: KindNull} }
func Bool(v bool) Value      { return Value{kind: KindBool, b: v} }
func Int(v int64) Value      { return Value{kind: KindInt, i: v} }
func Float(v float64) Value  { return Value{kind: KindFloat, f: v} }
func String(v string) Value  { return Value{kind: KindString, s: v} }
func Time(v time.Time) Value { return Value{kind: KindTime, t: v.UTC()} }
func List(vs ...Value) Value { return Value{kind: KindList, list: append([]Value(nil), vs...)} }

func (v Value) Kind() Kind         { return v.kind }
func (v Value) BoolVal() bool      { return v.b }
func (v Value) IntVal() int64      { return v.i }
func (v Value) FloatVal() float64  { return v.f }
func (v Value) StringVal() string  { return v.s }
func (v Value) TimeVal() time.Time { return v.t }
func (v Value) ListVal() []Value   { return v.list }

type wireValue struct {
	T Kind            `json:"t"`
	V json.RawMessage `json:"v,omitempty"`
}

func (v Value) MarshalJSON() ([]byte, error) {
	w := wireValue{T: v.kind}
	var err error
	switch v.kind {
	case KindNull:
		// omit v
	case KindBool:
		w.V, err = json.Marshal(v.b)
	case KindInt:
		w.V, err = json.Marshal(v.i)
	case KindFloat:
		if math.IsNaN(v.f) || math.IsInf(v.f, 0) {
			return nil, fmt.Errorf("predicate: non-finite float value")
		}
		w.V, err = json.Marshal(v.f)
	case KindString:
		w.V, err = json.Marshal(v.s)
	case KindTime:
		w.V, err = json.Marshal(v.t.UTC().Format(time.RFC3339Nano))
	case KindList:
		items := v.list
		if items == nil {
			items = []Value{}
		}
		w.V, err = json.Marshal(items)
	default:
		return nil, fmt.Errorf("predicate: unknown value kind %q", v.kind)
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(w)
}

func (v *Value) UnmarshalJSON(data []byte) error {
	var w wireValue
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	switch w.T {
	case KindNull:
		*v = Null()
	case KindBool:
		var b bool
		if err := json.Unmarshal(w.V, &b); err != nil {
			return fmt.Errorf("predicate: invalid bool value: %w", err)
		}
		*v = Bool(b)
	case KindInt:
		var i int64
		if err := json.Unmarshal(w.V, &i); err != nil {
			return fmt.Errorf("predicate: invalid int value: %w", err)
		}
		*v = Int(i)
	case KindFloat:
		var f float64
		if err := json.Unmarshal(w.V, &f); err != nil {
			return fmt.Errorf("predicate: invalid float value: %w", err)
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return fmt.Errorf("predicate: non-finite float value")
		}
		*v = Float(f)
	case KindString:
		var s string
		if err := json.Unmarshal(w.V, &s); err != nil {
			return fmt.Errorf("predicate: invalid string value: %w", err)
		}
		*v = String(s)
	case KindTime:
		var s string
		if err := json.Unmarshal(w.V, &s); err != nil {
			return fmt.Errorf("predicate: invalid time value: %w", err)
		}
		t, err := time.Parse(time.RFC3339Nano, s)
		if err != nil {
			return fmt.Errorf("predicate: invalid RFC3339 time %q: %w", s, err)
		}
		*v = Time(t)
	case KindList:
		var items []Value
		if err := json.Unmarshal(w.V, &items); err != nil {
			return fmt.Errorf("predicate: invalid list value: %w", err)
		}
		*v = List(items...)
	default:
		return fmt.Errorf("predicate: unknown value kind %q", w.T)
	}
	return nil
}
