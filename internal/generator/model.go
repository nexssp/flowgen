package generator

type ImportSpec struct {
	Alias string
	Path  string
}

type ErrorRule struct {
	MatchKind      string // "is" or "as"
	Matcher        string // a generated Go expression or type expression
	KindConstant   string
	MessageLiteral string
}

type ActionSpec struct {
	FunctionName    string
	LibraryAlias    string
	Name            string
	Description     string
	RequestType     string
	ResponseType    string
	HasContext      bool
	TrailingContext bool
	ReturnsError    bool
	ZeroArg         bool
	MultiReturn     bool
	ResultCount     int
	ErrorRules      []ErrorRule
}

type TypeDefField struct {
	Name string
	Type string
}

type TypeDef struct {
	Name   string
	Fields []TypeDefField
}

type BundleSpec struct {
	PackageName string
	ID          string
	Imports     []ImportSpec
	Actions     []ActionSpec
	TypeDefs    []TypeDef
	Types       []TypeShape
}

type TypeShape struct {
	Name   string
	Fields []TypeShapeField
}

type TypeShapeField struct {
	Name string
	Type string
}
