package predicate

type Expr interface {
	isExpr()
}

type Op string

const (
	OpEq       Op = "eq"
	OpNe       Op = "ne"
	OpLt       Op = "lt"
	OpLte      Op = "lte"
	OpGt       Op = "gt"
	OpGte      Op = "gte"
	OpIn       Op = "in"
	OpPrefix   Op = "prefix"
	OpRegex    Op = "regex"
	OpContains Op = "contains"
)

type Direction string

const (
	DirOut Direction = "out"
	DirIn  Direction = "in"
	DirAny Direction = "any"
)

type (
	TrueExpr struct{}
	AndExpr  struct{ Terms []Expr }
	OrExpr   struct{ Terms []Expr }
	NotExpr  struct{ Term Expr }
	CmpExpr  struct {
		Path  string
		Op    Op
		Value Value
	}
	ExistsExpr  struct{ Path string }
	HasEdgeExpr struct {
		Dir      Direction
		EdgeType string
		Where    Expr
	}
)

func (*TrueExpr) isExpr()    {}
func (*AndExpr) isExpr()     {}
func (*OrExpr) isExpr()      {}
func (*NotExpr) isExpr()     {}
func (*CmpExpr) isExpr()     {}
func (*ExistsExpr) isExpr()  {}
func (*HasEdgeExpr) isExpr() {}

// Constructors
func True() *TrueExpr                { return &TrueExpr{} }
func And(terms ...Expr) *AndExpr     { return &AndExpr{Terms: terms} }
func Or(terms ...Expr) *OrExpr       { return &OrExpr{Terms: terms} }
func Not(term Expr) *NotExpr         { return &NotExpr{Term: term} }
func Exists(path string) *ExistsExpr { return &ExistsExpr{Path: path} }

func Eq(path string, v Value) *CmpExpr     { return &CmpExpr{Path: path, Op: OpEq, Value: v} }
func Ne(path string, v Value) *CmpExpr     { return &CmpExpr{Path: path, Op: OpNe, Value: v} }
func Lt(path string, v Value) *CmpExpr     { return &CmpExpr{Path: path, Op: OpLt, Value: v} }
func Lte(path string, v Value) *CmpExpr    { return &CmpExpr{Path: path, Op: OpLte, Value: v} }
func Gt(path string, v Value) *CmpExpr     { return &CmpExpr{Path: path, Op: OpGt, Value: v} }
func Gte(path string, v Value) *CmpExpr    { return &CmpExpr{Path: path, Op: OpGte, Value: v} }
func In(path string, vs ...Value) *CmpExpr { return &CmpExpr{Path: path, Op: OpIn, Value: List(vs...)} }
func Prefix(path, p string) *CmpExpr       { return &CmpExpr{Path: path, Op: OpPrefix, Value: String(p)} }
func Regex(path, pattern string) *CmpExpr {
	return &CmpExpr{Path: path, Op: OpRegex, Value: String(pattern)}
}
func Contains(path string, v Value) *CmpExpr {
	return &CmpExpr{Path: path, Op: OpContains, Value: v}
}

func HasEdge(dir Direction, edgeType string, where Expr) *HasEdgeExpr {
	return &HasEdgeExpr{Dir: dir, EdgeType: edgeType, Where: where}
}
