package predicate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

const (
	FormatVersion  = 1
	maxDecodeDepth = 64
)

type wireEnvelope struct {
	V    int             `json:"v"`
	Expr json.RawMessage `json:"expr"`
}

type wireExpr struct {
	Op       string            `json:"op"`
	Terms    []json.RawMessage `json:"terms,omitempty"`
	Term     json.RawMessage   `json:"term,omitempty"`
	Path     string            `json:"path,omitempty"`
	Val      *Value            `json:"val,omitempty"`
	Dir      Direction         `json:"dir,omitempty"`
	EdgeType string            `json:"edge_type,omitempty"`
	Where    json.RawMessage   `json:"where,omitempty"`
}

// MarshalJSON encodes expr into the versioned v1 JSON envelope.
func MarshalJSON(expr Expr) ([]byte, error) {
	if err := Validate(expr, nil); err != nil {
		return nil, err
	}
	raw, err := encodeExpr(expr)
	if err != nil {
		return nil, err
	}
	return json.Marshal(wireEnvelope{V: FormatVersion, Expr: raw})
}

func encodeExpr(expr Expr) (json.RawMessage, error) {
	var w wireExpr
	switch e := expr.(type) {
	case *TrueExpr:
		w.Op = "true"
	case *AndExpr:
		w.Op = "and"
		w.Terms = make([]json.RawMessage, len(e.Terms))
		for i, t := range e.Terms {
			b, err := encodeExpr(t)
			if err != nil {
				return nil, err
			}
			w.Terms[i] = b
		}
	case *OrExpr:
		w.Op = "or"
		w.Terms = make([]json.RawMessage, len(e.Terms))
		for i, t := range e.Terms {
			b, err := encodeExpr(t)
			if err != nil {
				return nil, err
			}
			w.Terms[i] = b
		}
	case *NotExpr:
		w.Op = "not"
		b, err := encodeExpr(e.Term)
		if err != nil {
			return nil, err
		}
		w.Term = b
	case *ExistsExpr:
		w.Op = "exists"
		w.Path = e.Path
	case *CmpExpr:
		w.Op = string(e.Op)
		w.Path = e.Path
		v := e.Value
		w.Val = &v
	case *HasEdgeExpr:
		w.Op = "has_edge"
		w.Dir = e.Dir
		w.EdgeType = e.EdgeType
		if e.Where != nil {
			b, err := encodeExpr(e.Where)
			if err != nil {
				return nil, err
			}
			w.Where = b
		}
	default:
		return nil, fmt.Errorf("predicate: unsupported expr %T", expr)
	}
	return json.Marshal(w)
}

// UnmarshalJSON decodes a versioned v1 JSON envelope into an Expr.
func UnmarshalJSON(data []byte) (Expr, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var env wireEnvelope
	if err := dec.Decode(&env); err != nil {
		return nil, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return nil, fmt.Errorf("predicate: trailing data after JSON envelope")
	}
	if env.V != FormatVersion {
		return nil, fmt.Errorf("predicate: unsupported format version %d", env.V)
	}
	if len(env.Expr) == 0 {
		return nil, fmt.Errorf("predicate: missing expr")
	}
	expr, err := decodeExpr(env.Expr, 0)
	if err != nil {
		return nil, err
	}
	if err := Validate(expr, nil); err != nil {
		return nil, err
	}
	return expr, nil
}

func decodeExpr(raw json.RawMessage, depth int) (Expr, error) {
	if depth > maxDecodeDepth {
		return nil, fmt.Errorf("predicate: max nesting depth %d exceeded", maxDecodeDepth)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var w wireExpr
	if err := dec.Decode(&w); err != nil {
		return nil, err
	}
	switch w.Op {
	case "true":
		return True(), nil
	case "and":
		terms, err := decodeList(w.Terms, depth+1)
		if err != nil {
			return nil, err
		}
		return And(terms...), nil
	case "or":
		terms, err := decodeList(w.Terms, depth+1)
		if err != nil {
			return nil, err
		}
		return Or(terms...), nil
	case "not":
		if len(w.Term) == 0 {
			return nil, fmt.Errorf("predicate: not missing term")
		}
		t, err := decodeExpr(w.Term, depth+1)
		if err != nil {
			return nil, err
		}
		return Not(t), nil
	case "exists":
		return Exists(w.Path), nil
	case "has_edge":
		var where Expr
		if len(w.Where) > 0 && string(w.Where) != "null" {
			var err error
			where, err = decodeExpr(w.Where, depth+1)
			if err != nil {
				return nil, err
			}
		}
		return HasEdge(w.Dir, w.EdgeType, where), nil
	case string(OpEq), string(OpNe), string(OpLt), string(OpLte),
		string(OpGt), string(OpGte), string(OpIn), string(OpPrefix), string(OpRegex), string(OpContains):
		if w.Val == nil {
			return nil, fmt.Errorf("predicate: op %q missing val", w.Op)
		}
		return &CmpExpr{Path: w.Path, Op: Op(w.Op), Value: *w.Val}, nil
	default:
		return nil, fmt.Errorf("predicate: unknown op %q", w.Op)
	}
}

func decodeList(raws []json.RawMessage, depth int) ([]Expr, error) {
	out := make([]Expr, len(raws))
	for i, r := range raws {
		e, err := decodeExpr(r, depth)
		if err != nil {
			return nil, err
		}
		out[i] = e
	}
	return out, nil
}
