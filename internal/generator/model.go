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
	FunctionName string
	LibraryAlias string
	Name         string
	Description  string
	RequestType  string
	ResponseType string
	HasContext   bool
	ReturnsError bool
	ErrorRules   []ErrorRule
}

type BundleSpec struct {
	PackageName string
	ID          string
	Imports     []ImportSpec
	Actions     []ActionSpec
}
