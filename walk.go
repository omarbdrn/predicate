package predicate

// Walk traverses expr in pre-order, invoking fn on each node.
// Traversal stops immediately if fn returns a non-nil error.
func Walk(expr Expr, fn func(Expr) error) error {
	if expr == nil {
		return nil
	}
	if err := fn(expr); err != nil {
		return err
	}
	switch e := expr.(type) {
	case *AndExpr:
		for _, t := range e.Terms {
			if err := Walk(t, fn); err != nil {
				return err
			}
		}
	case *OrExpr:
		for _, t := range e.Terms {
			if err := Walk(t, fn); err != nil {
				return err
			}
		}
	case *NotExpr:
		return Walk(e.Term, fn)
	case *HasEdgeExpr:
		if e.Where != nil {
			return Walk(e.Where, fn)
		}
	}
	return nil
}
