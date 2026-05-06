package main

// rules.go - Data types and text-based parsing for SHACL 1.2 inference rules
// expressed in standard logic programming (Datalog-for-RDF) notation.
//
// # Syntax
//
// PREFIX declarations (optional, reuse SPARQL/Turtle convention):
//
//	PREFIX ex:  <http://example.com/>
//	PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>
//
// A rule has a head (one or more triple templates) and an optional body
// (comma-separated body elements). Rules end with a period '.'.
//
//	# A fact (no body):
//	(?x ex:childOf ?y) .
//
//	# A rule – infer childOf from fatherOf:
//	(?x ex:childOf ?y) :- (?y ex:fatherOf ?x) .
//
//	# Recursive ancestry:
//	(?a ex:ancestorOf ?b) :- (?a ex:ancestorOf ?c), (?c ex:ancestorOf ?b) .
//
//	# Multiple head triples:
//	(?x ex:childOf ?y) (?y ex:parentOf ?x) :- (?y ex:fatherOf ?x) .
//
//	# Negation as failure:
//	(?x ex:hasName ?x) :-
//	    (?x rdf:type ex:Person),
//	    NOT { (?x ex:hasName ?n) } .
//
// # LP-to-SHACL correspondence
//
// This notation corresponds directly to SHACL 1.2 Rules abstract syntax:
//   - Head triple templates  →  srl:head  (triple templates)
//   - Body triple patterns   →  triple pattern elements
//   - NOT { ... }            →  negation elements
//
//  but with extensions, such as general higher-arity atoms

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alecthomas/participle"
	"github.com/alecthomas/participle/lexer"
	rdf "github.com/cem-okulmus/rdf2go-1"
)

// ──────────────────────────────────────────────────────────────────────────────
// Data types
// ──────────────────────────────────────────────────────────────────────────────

// TermKind identifies what kind of RDF term a RuleTerm is.
type TermKind int

const (
	// TermVariable is a query variable, written as ?name.
	TermVariable TermKind = iota
	// TermIRI is a full IRI (<http://...>) or a prefixed name (prefix:local).
	TermIRI
	// TermLiteral is an RDF literal: string "...", number 42, boolean true/false.
	TermLiteral
)

// RuleTerm is an RDF term as it appears inside a SHACL inference rule.
type RuleTerm struct {
	Kind  TermKind
	Value string // Variable: name without '?'; IRI: full text; Literal: full text
}

// String returns the canonical LP-notation string for the term.
func (t RuleTerm) String() string {
	if t.Kind == TermVariable {
		return "?" + t.Value
	}
	return t.Value
}

// AtomKind distinguishes triple atoms from general higher-arity atoms.
type AtomKind int

const (
	// AtomTriple is a standard RDF triple, written as (?s :p ?o) or ?s :p ?o.
	AtomTriple AtomKind = iota
	// AtomGeneral is a higher-arity predicate application, written as :p(?t1,...,?tn).
	AtomGeneral
)

// RuleAtom is an atomic formula in a rule: either a triple atom or a general
// higher-arity atom. It is used in both the rule head and the rule body.
//
// Triple atom:  (?s :p ?o)  or  ?s :p ?o
// General atom: :p(?x, ?y, ?z)
type RuleAtom struct {
	Kind AtomKind

	// AtomTriple fields:
	Subject   RuleTerm
	Predicate RuleTerm
	Object    RuleTerm

	// AtomGeneral fields:
	predicateName RuleTerm   // IRI or prefixed name of the predicate
	Args          []RuleTerm // argument terms
}

// String returns the LP-notation string for the atom.
// Triple atoms are rendered as (?s :p ?o); general atoms as :p(?x,?y).
func (a RuleAtom) String() string {
	switch a.Kind {
	case AtomTriple:
		return fmt.Sprintf("(%s %s %s)", a.Subject, a.Predicate, a.Object)
	case AtomGeneral:
		parts := make([]string, len(a.Args))
		for i, arg := range a.Args {
			parts[i] = arg.String()
		}
		return fmt.Sprintf("%s(%s)", a.predicateName, strings.Join(parts, ","))
	}
	return ""
}

// ComparisonOp is the operator used in an equality or inequality constraint.
type ComparisonOp int

const (
	// CompEqual is the = operator.
	CompEqual ComparisonOp = iota
	// CompNotEqual is the != operator.
	CompNotEqual
)

// RuleComparison is an equality or inequality constraint between two terms,
// written as ?x = ?y or ?x != ?y in the rule body. Both operands must be
// bound by positive body atoms (DLV safety requirement).
type RuleComparison struct {
	Left  RuleTerm
	Op    ComparisonOp
	Right RuleTerm
}

// String returns the LP-notation string for the comparison.
func (c RuleComparison) String() string {
	op := "="
	if c.Op == CompNotEqual {
		op = "!="
	}
	return c.Left.String() + " " + op + " " + c.Right.String()
}

// RuleBody is one element in the body of a SHACLInferenceRule.
// The active fields depend on Kind.
type RuleBody struct {
	// positive body atoms
	Atoms []RuleAtom

	NegatedAtoms []RuleAtom

	// Comparisons holds equality and inequality constraints, e.g. ?x != ?y or ?z = "lit".
	Comparisons []RuleComparison
}

// String serialises the body element in LP notation.
func (b RuleBody) String() string {
	parts := make([]string, len(b.Atoms))
	for i, a := range b.Atoms {
		parts[i] = a.String()
	}
	if len(b.NegatedAtoms) > 0 {
		partsNeg := make([]string, len(b.NegatedAtoms))
		for i, a := range b.NegatedAtoms {
			partsNeg[i] = a.String()
		}
		parts = append(parts, "NOT { "+strings.Join(partsNeg, ", ")+" }")
	}
	for _, c := range b.Comparisons {
		parts = append(parts, c.String())
	}
	return strings.Join(parts, ", ")
}

// len returns the total number of body elements (atoms, negated atoms, and comparisons).
func (b RuleBody) len() int {
	return len(b.Atoms) + len(b.NegatedAtoms) + len(b.Comparisons)
}

// Rule is a single Rule following SHACL 1.2 inference-Rule semantics,
// expressed in logic programming notation.
//
// The head is a single atom (triple or general) asserted when all body conditions
// hold. An empty body makes the Rule a ground fact.
//
// Stratum is the stratum number assigned to this rule for stratified evaluation.
// A value of 0 means no stratum annotation (only valid in the default iterated mode).
type Rule struct {
	Stratum int
	Head    RuleAtom
	Body    RuleBody
}

// IsFact returns true when the rule has no body (it is a base assertion).
func (r Rule) IsFact() bool { return r.Body.len() == 0 }

// String serialises the rule in LP notation:
//
//	[1] (?s ex:p ?o) :-
//	    (?s ex:r ?v),
//	    NOT { (?s ex:blocked ?v) } .
func (r Rule) String() string {
	var sb strings.Builder

	if r.Stratum > 0 {
		sb.WriteString(fmt.Sprintf("[%d] ", r.Stratum))
	}
	sb.WriteString(r.Head.String())

	if r.Body.len() > 0 {
		sb.WriteString(" :-")
		sb.WriteString(r.Body.String())
	}

	sb.WriteString(" .")
	return sb.String()
}

// RuleSet is a program: a collection of SHACL inference rules together with
// namespace prefix declarations. It corresponds to the "rule set" in SHACL 1.2
// Rules abstract syntax.
type RuleSet struct {
	// Prefixes maps each prefix abbreviation (e.g. "ex:") to its full IRI base.
	Prefixes map[string]string
	// Rules is the ordered list of inference rules.
	Rules []Rule
}

// StringGeneral adds another flag to avoid prefix declarations if so desired
func (rs RuleSet) StringGeneral(showPrefix bool) string {
	var sb strings.Builder

	// Output prefix declarations sorted by key for deterministic output.
	keys := make([]string, 0, len(rs.Prefixes))
	for k := range rs.Prefixes {
		keys = append(keys, k)
	}
	// simple insertion sort – prefix lists are tiny
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	if showPrefix {
		for _, k := range keys {
			sb.WriteString(fmt.Sprintf("PREFIX %s <%s>\n", k, rs.Prefixes[k]))
		}
	}
	if len(rs.Prefixes) > 0 && len(rs.Rules) > 0 {
		sb.WriteRune('\n')
	}

	for _, r := range rs.Rules {
		sb.WriteString(r.String())
		sb.WriteRune('\n')
	}

	return sb.String()
}

// String serialises the rule set in LP notation, prefix declarations first.
func (rs RuleSet) String() string {
	return rs.StringGeneral(true)
}

func ruleAtomToSPAQRL(predicateName string) (out SparqlQueryFlat) {

	out.head = fmt.Sprintf("(%s AS ?q) ?s ?o", predicateName)

	out.body = []string{fmt.Sprintf("?s %s ?o . \n", predicateName)}
	return out
}

func unwrapPrefix(iri string, prefixes map[string]string) string {
	for prefix, base := range prefixes {
		if strings.HasPrefix(iri, prefix) {
			return strings.Replace(iri, prefix, base, 1)
		}
	}
	return iri
}

func (r RuleAtom) serialise(prefix map[string]string) string {
	switch r.Kind {
	case AtomTriple:

		s := rewriteRuleTerm(r.Subject, prefix)
		// fmt.Println("before encode ", r.Predicate, "after encode", rewriteRuleTerm(r.Predicate, prefix))
		p := rewriteRuleTerm(r.Predicate, prefix)
		o := rewriteRuleTerm(r.Object, prefix)

		return fmt.Sprintf("%s(%s,%s)", p, s, o)
	case AtomGeneral:
		s := rewriteRuleTerm(r.predicateName, prefix)
		parts := make([]string, len(r.Args))
		for i, arg := range r.Args {
			parts[i] = rewriteRuleTerm(arg, prefix)
		}
		return fmt.Sprintf("%s(%s)", s, strings.Join(parts, ","))
	default:
		return ""
	}
}

func (c RuleComparison) serialise(prefixes map[string]string) string {
	left := rewriteRuleTerm(c.Left, prefixes)
	right := rewriteRuleTerm(c.Right, prefixes)
	op := "="
	if c.Op == CompNotEqual {
		op = "!="
	}
	return left + " " + op + " " + right
}

// CompileIntoLP transforms a SHACLRuleSet into a logic program ready for serialisation and execution.
// Also supports taking as input a set of SHACL decoration from a previous run of SHACL evaluation, to make
// available to the program during its next evaluation
func (rs RuleSet) CompileIntoLP(ep *SparqlEndpoint, shapeNames []Table[rdf.Term], logNameToIRI map[string]string) (lp serialisedProgram, tripleHeadPredicates map[string]struct{}) {

	triplePredicates := make(map[string]struct{}) // set of all predicate names appearing in any triple atom in rule body

	tripleHeadPredicates = make(map[string]struct{}) // set of all predicate names appearing in any triple atom in rule head

	for _, r := range rs.Rules {
		if r.Head.Kind == AtomTriple {
			tripleHeadPredicates[unwrapPrefix(r.Head.Predicate.Value, rs.Prefixes)] = struct{}{}
		}
		for _, b := range r.Body.Atoms {
			if b.Kind == AtomTriple {
				triplePredicates[b.Predicate.Value] = struct{}{}
			}
		}
		for _, b := range r.Body.NegatedAtoms {
			if b.Kind == AtomTriple {
				triplePredicates[b.Predicate.Value] = struct{}{}
			}
		}
	}

	//  add all the RDF triples relevant for the atom triples as facts to the LP
	// by first compiling the triple patterns into SPARQL queries, executing them, and converting the results into LP facts.
	for predicateName := range triplePredicates {

		sparqlQuery := ruleAtomToSPAQRL(predicateName)
		sparqlQuery.graph = ep.GetGraph()
		results := ep.QueryFlat(sparqlQuery)

		// fmt.Println("len of results ", results.Len())

		for res := range results.IterRows() {
			// fmt.Println("before encode ", res[0], " after encode ", rewrite(res[0]))
			fact := serialisedRule{
				head: fmt.Sprint(rewrite(res[0]), "(", rewrite(res[1]), ",", rewrite(res[2]), ")"),
			}
			lp.rules = append(lp.rules, fact)
		}

	}

	// Add all decorated shapeNames as LP facts.
	// Rows are [predicate_term, node_term] from Answer()'s arity-2 table.
	// The predicate is an internal LP name (e.g. "Shape5"); look it up in logNameToIRI
	// to get the external IRI so it encodes consistently with how the rule atom is serialised.
	for _, t := range shapeNames {
		for row := range t.IterRows() {
			if len(row) < 2 {
				continue
			}
			iriStr, ok := logNameToIRI[row[0].RawValue()]
			if !ok {
				continue
			}
			predicate := rewrite(rdf.Resource{URI: iriStr})
			fact := serialisedRule{
				head: fmt.Sprintf("%s(%s)", predicate, rewrite(row[1])),
			}
			lp.rules = append(lp.rules, fact)
		}
	}

	// for each rule in the ruleSet, produce one serialised rule
	for _, r := range rs.Rules {
		var bodyParts []string
		for _, b := range r.Body.Atoms {
			bodyParts = append(bodyParts, b.serialise(rs.Prefixes))
		}
		for _, b := range r.Body.NegatedAtoms {
			bodyParts = append(bodyParts, "not "+b.serialise(rs.Prefixes))
		}
		for _, cmp := range r.Body.Comparisons {
			bodyParts = append(bodyParts, cmp.serialise(rs.Prefixes))
		}
		rule := serialisedRule{
			head: r.Head.serialise(rs.Prefixes),
			body: bodyParts,
		}
		lp.rules = append(lp.rules, rule)
	}

	return lp, tripleHeadPredicates
}

// ──────────────────────────────────────────────────────────────────────────────
// Public parsing API
// ──────────────────────────────────────────────────────────────────────────────

var rlLexer = lexer.Must(lexer.Regexp(`(?P<Comment>(?:#|//|%).*?(?:\n|$))|(?P<Whitespace>\s+)|(?P<Prefix>(?i:PREFIX)\b)|(?P<Not>(?i:NOT)\b)|(?P<Arrow>:-)|(?P<IRIRef><[^>\n]*>)|(?P<PName>(?:[A-Za-z_][A-Za-z0-9_-]*:[A-Za-z0-9_.-]*|:[A-Za-z0-9_.-]+))|(?P<Var>\?[A-Za-z_][A-Za-z0-9_]*)|(?P<String>"(?:[^"\\]|\\.)*"(?:\^\^(?:<[^>\n]*>|(?:[A-Za-z_][A-Za-z0-9_-]*:[A-Za-z0-9_.-]*|:[A-Za-z0-9_.-]+)|[A-Za-z_][A-Za-z0-9_-]*)|@[A-Za-z-]+)?)|(?P<Number>[+-]?(?:\d+(?:\.\d*)?|\.\d+))|(?P<Bool>(?i:true|false)\b)|(?P<Ident>[A-Za-z_][A-Za-z0-9_-]*)|(?P<StratumDecl>\[\d+\])|(?P<CompOp>!=|=)|(?P<Punct>[().,{}])`))

var rlRuleParser = participle.MustBuild(
	&rlRuleAST{},
	participle.Lexer(rlLexer),
	participle.Elide("Whitespace", "Comment"),
	participle.UseLookahead(4),
)

var rlRuleSetParser = participle.MustBuild(
	&rlRuleSetAST{},
	participle.Lexer(rlLexer),
	participle.Elide("Whitespace", "Comment"),
	participle.UseLookahead(4),
)

type rlTerm struct {
	Var    *string `parser:"  @Var"`
	IRIRef *string `parser:"| @IRIRef"`
	PName  *string `parser:"| @PName"`
	String *string `parser:"| @String"`
	Number *string `parser:"| @Number"`
	Bool   *string `parser:"| @Bool"`
	Ident  *string `parser:"| @Ident"`
}

func (t *rlTerm) toRuleTerm() RuleTerm {
	switch {
	case t.Var != nil:
		return RuleTerm{Kind: TermVariable, Value: strings.TrimPrefix(*t.Var, "?")}
	case t.IRIRef != nil:
		return RuleTerm{Kind: TermIRI, Value: *t.IRIRef}
	case t.PName != nil:
		return RuleTerm{Kind: TermIRI, Value: *t.PName}
	case t.String != nil:
		return RuleTerm{Kind: TermLiteral, Value: *t.String}
	case t.Number != nil:
		return RuleTerm{Kind: TermLiteral, Value: *t.Number}
	case t.Bool != nil:
		return RuleTerm{Kind: TermLiteral, Value: strings.ToLower(*t.Bool)}
	default:
		return RuleTerm{Kind: TermIRI, Value: *t.Ident}
	}
}

type rlFunctor struct {
	IRIRef *string `parser:"  @IRIRef"`
	PName  *string `parser:"| @PName"`
	Ident  *string `parser:"| @Ident"`
}

func (f *rlFunctor) toRuleTerm() RuleTerm {
	switch {
	case f.IRIRef != nil:
		return RuleTerm{Kind: TermIRI, Value: *f.IRIRef}
	case f.PName != nil:
		return RuleTerm{Kind: TermIRI, Value: *f.PName}
	default:
		return RuleTerm{Kind: TermIRI, Value: *f.Ident}
	}
}

type rlParenTripleAtom struct {
	Subject   *rlTerm `parser:"\"(\" @@"`
	Predicate *rlTerm `parser:"@@"`
	Object    *rlTerm `parser:"@@ \")\""`
}

type rlBareTripleAtom struct {
	Subject   *rlTerm `parser:"@@"`
	Predicate *rlTerm `parser:"@@"`
	Object    *rlTerm `parser:"@@"`
}

type rlGeneralAtom struct {
	Functor *rlFunctor `parser:"@@ \"(\""`
	Args    []*rlTerm  `parser:"[ @@ { \",\" @@ } ] \")\""`
}

type rlAtomAST struct {
	ParenTriple *rlParenTripleAtom `parser:"  @@"`
	General     *rlGeneralAtom     `parser:"| @@"`
	BareTriple  *rlBareTripleAtom  `parser:"| @@"`
}

func (a *rlAtomAST) toRuleAtom() RuleAtom {
	switch {
	case a.ParenTriple != nil:
		return RuleAtom{
			Kind:      AtomTriple,
			Subject:   a.ParenTriple.Subject.toRuleTerm(),
			Predicate: a.ParenTriple.Predicate.toRuleTerm(),
			Object:    a.ParenTriple.Object.toRuleTerm(),
		}
	case a.General != nil:
		args := make([]RuleTerm, len(a.General.Args))
		for i, arg := range a.General.Args {
			args[i] = arg.toRuleTerm()
		}
		return RuleAtom{
			Kind:          AtomGeneral,
			predicateName: a.General.Functor.toRuleTerm(),
			Args:          args,
		}
	default:
		return RuleAtom{
			Kind:      AtomTriple,
			Subject:   a.BareTriple.Subject.toRuleTerm(),
			Predicate: a.BareTriple.Predicate.toRuleTerm(),
			Object:    a.BareTriple.Object.toRuleTerm(),
		}
	}
}

type rlNegation struct {
	Keyword string       `parser:"@Not \"{\""`
	Atoms   []*rlAtomAST `parser:"[ @@ { \",\" @@ } ] \"}\""`
}

// rlComparison represents an equality or inequality constraint in a rule body,
// e.g. ?x != ?y or ?z = "someLiteral".
type rlComparison struct {
	Left  *rlTerm `parser:"@@"`
	Op    string  `parser:"@CompOp"`
	Right *rlTerm `parser:"@@"`
}

func (c *rlComparison) toRuleComparison() RuleComparison {
	op := CompEqual
	if c.Op == "!=" {
		op = CompNotEqual
	}
	return RuleComparison{Left: c.Left.toRuleTerm(), Op: op, Right: c.Right.toRuleTerm()}
}

// rlBodyItem is one element in a rule body: a negation block, a comparison constraint, or a positive atom.
type rlBodyItem struct {
	Negation   *rlNegation   `parser:"  @@"`
	Comparison *rlComparison `parser:"| @@"`
	Atom       *rlAtomAST    `parser:"| @@"`
}

type rlBodyAST struct {
	Items []*rlBodyItem `parser:"@@ { \",\" @@ }"`
}

func (b *rlBodyAST) toBodyElement() RuleBody {
	var atoms, negated []RuleAtom
	var comparisons []RuleComparison
	for _, item := range b.Items {
		if item.Negation != nil {
			for _, a := range item.Negation.Atoms {
				negated = append(negated, a.toRuleAtom())
			}
		} else if item.Comparison != nil {
			comparisons = append(comparisons, item.Comparison.toRuleComparison())
		} else {
			atoms = append(atoms, item.Atom.toRuleAtom())
		}
	}
	return RuleBody{Atoms: atoms, NegatedAtoms: negated, Comparisons: comparisons}
}

type rlRuleTail struct {
	Arrow string     `parser:"@Arrow"`
	Body  *rlBodyAST `parser:" @@ "`
}

type rlRuleAST struct {
	Stratum *string     `parser:"[ @StratumDecl ]"`
	Head    *rlAtomAST  `parser:"@@"`
	Tail    *rlRuleTail `parser:"[ @@ ] \".\""`
}

func (r *rlRuleAST) toRule() Rule {
	out := Rule{Head: r.Head.toRuleAtom()}
	if r.Stratum != nil {
		s := strings.TrimSuffix(strings.TrimPrefix(*r.Stratum, "["), "]")
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			out.Stratum = n
		}
	}
	if r.Tail == nil {
		return out
	}
	out.Body = r.Tail.Body.toBodyElement()
	return out
}

type rlPrefixDecl struct {
	Keyword string `parser:"@Prefix"`
	Name    string `parser:"@PName"`
	IRI     string `parser:"@IRIRef"`
}

func (p *rlPrefixDecl) toPrefixMapping() (string, string, error) {
	if !strings.HasSuffix(p.Name, ":") {
		return "", "", fmt.Errorf("PREFIX: expected label ending in ':', got %q", p.Name)
	}
	return p.Name, strings.TrimSuffix(strings.TrimPrefix(p.IRI, "<"), ">"), nil
}

type rlStatement struct {
	Prefix *rlPrefixDecl `parser:"  @@"`
	Rule   *rlRuleAST    `parser:"| @@"`
}

type rlRuleSetAST struct {
	Statements []*rlStatement `parser:"@@*"`
}

// ParseRule parses a single inference rule from text.
// The text must contain exactly one complete rule terminated by '.'.
func ParseRule(s string) (Rule, error) {
	var ast rlRuleAST
	err := rlRuleParser.ParseString(s, &ast)
	if err != nil {
		return Rule{}, err
	}
	return ast.toRule(), nil
}

// ParseRuleSet parses a complete rule program from text.
// The text may begin with zero or more PREFIX declarations followed by zero or
// more rules, each terminated by '.'.
func ParseRuleSet(s string) (RuleSet, error) {
	var ast rlRuleSetAST
	err := rlRuleSetParser.ParseString(s, &ast)
	if err != nil {
		return RuleSet{}, err
	}
	result := RuleSet{Prefixes: make(map[string]string)}
	for _, stmt := range ast.Statements {
		if stmt.Prefix != nil {
			prefix, iri, err := stmt.Prefix.toPrefixMapping()
			if err != nil {
				return RuleSet{}, err
			}
			result.Prefixes[prefix] = iri
			continue
		}
		result.Rules = append(result.Rules, stmt.Rule.toRule())
	}
	return result, nil
}

// FilterByStratum returns a new RuleSet containing only rules with the given stratum number.
func (rs RuleSet) FilterByStratum(n int) *RuleSet {
	out := &RuleSet{Prefixes: rs.Prefixes}
	for _, r := range rs.Rules {
		if r.Stratum == n {
			out.Rules = append(out.Rules, r)
		}
	}
	return out
}

// MaxStratum returns the highest stratum number across all rules, or 0 if none are annotated.
func (rs *RuleSet) MaxStratum() int {
	if rs == nil {
		return 0
	}
	max := 0
	for _, r := range rs.Rules {
		if r.Stratum > max {
			max = r.Stratum
		}
	}
	return max
}

// ValidateStrata returns an error if any rule lacks a stratum annotation (Stratum == 0).
// This must pass before stratified evaluation can proceed.
func (rs *RuleSet) ValidateStrata() error {
	if rs == nil {
		return nil
	}
	var missing []int
	for i, r := range rs.Rules {
		if r.Stratum == 0 {
			missing = append(missing, i+1)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("stratified mode requires all rules to have a [N] stratum annotation; missing on rule(s) at position(s): %v", missing)
	}
	return nil
}
