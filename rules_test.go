package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	rdf "github.com/cem-okulmus/rdf2go-1"
)

// ──────────────────────────────────────────────────────────────────────────────
// ParseRule tests
// ──────────────────────────────────────────────────────────────────────────────

func TestParseRule_Fact(t *testing.T) {
	r, err := ParseRule(`(?x ex:childOf ?y) .`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !r.IsFact() {
		t.Fatal("expected a fact (no body)")
	}
	if r.Head.Kind != AtomTriple {
		t.Fatalf("expected AtomTriple, got %d", r.Head.Kind)
	}
	if r.Head.Subject.Kind != TermVariable || r.Head.Subject.Value != "x" {
		t.Fatalf("unexpected subject: %+v", r.Head.Subject)
	}
	if r.Head.Predicate.Kind != TermIRI || r.Head.Predicate.Value != "ex:childOf" {
		t.Fatalf("unexpected predicate: %+v", r.Head.Predicate)
	}
	if r.Head.Object.Kind != TermVariable || r.Head.Object.Value != "y" {
		t.Fatalf("unexpected object: %+v", r.Head.Object)
	}
}

func TestParseRule_SimpleBody(t *testing.T) {
	r, err := ParseRule(`(?x ex:childOf ?y) :- (?y ex:fatherOf ?x) .`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.IsFact() {
		t.Fatal("expected a rule with body")
	}
	if r.Body.len() != 1 {
		t.Fatalf("expected 1 body element, got %d", r.Body.len())
	}
	atom := r.Body.Atoms[0]
	if atom.Subject.Value != "y" || atom.Predicate.Value != "ex:fatherOf" || atom.Object.Value != "x" {
		t.Fatalf("unexpected body atom: %v", atom)
	}
}

func TestParseRule_MultipleBodyElements(t *testing.T) {
	r, err := ParseRule(`(?a ex:ancestorOf ?b) :- (?a ex:ancestorOf ?c), (?c ex:ancestorOf ?b) .`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Body.len() != 2 {
		t.Fatalf("expected 2 body elements, got %d", r.Body.len())
	}
	// for i, b := range r.Body.Atoms {

	// 	if b.Kind != BodyAtom {
	// 		t.Fatalf("body[%d]: expected BodyAtom", i)
	// 	}
	// }
}

func TestParseRule_Negation(t *testing.T) {
	input := `(?x ex:hasName ?x) :- (?x rdf:type ex:Person), NOT { (?x ex:hasName ?n) } .`
	r, err := ParseRule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Body.len() != 2 {
		t.Fatalf("expected 2 body elements, got %d", r.Body.len())
	}
	// if r.Body[0].Kind != BodyAtom {
	// 	t.Fatal("body[0]: expected BodyAtom")
	// }
	// if r.Body[1].Kind != BodyNegation {
	// 	t.Fatal("body[1]: expected BodyNegation")
	// }
	// if len(r.Body[1].NegatedAtoms) != 1 {
	// 	t.Fatalf("expected 1 negated atom, got %d", len(r.Body[1].NegatedAtoms))
	// }
}

func TestParseRule_NegationMultipleAtoms(t *testing.T) {
	input := `(?x ex:ok ?x) :- NOT { (?x ex:a ?y), (?x ex:b ?z) } .`
	r, err := ParseRule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Body.len() != 2 {
		t.Fatalf("expected 2 body elements (2 atoms inside NOT block), got %d", r.Body.len())
	}

}

func TestParseRule_GeneralAtom(t *testing.T) {
	input := `ex:foo(?x, ?y) :- (?x rdf:type ex:Thing) .`
	r, err := ParseRule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Head.Kind != AtomGeneral {
		t.Fatalf("expected AtomGeneral head, got %d", r.Head.Kind)
	}
	if len(r.Head.Args) != 2 {
		t.Fatalf("expected 2 head args, got %d", len(r.Head.Args))
	}
}

func TestParseRule_IRIRef(t *testing.T) {
	input := `(?x <http://example.com/p> ?y) .`
	r, err := ParseRule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Head.Predicate.Value != "<http://example.com/p>" {
		t.Fatalf("unexpected predicate IRI: %s", r.Head.Predicate.Value)
	}
}

func TestParseRule_LiteralObject(t *testing.T) {
	input := `(?x ex:hasAge 42) .`
	r, err := ParseRule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Head.Object.Kind != TermLiteral || r.Head.Object.Value != "42" {
		t.Fatalf("unexpected literal object: %+v", r.Head.Object)
	}
}

func TestParseRule_StringLiteral(t *testing.T) {
	input := `(?x ex:hasName "Alice") .`
	r, err := ParseRule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Head.Object.Kind != TermLiteral || r.Head.Object.Value != `"Alice"` {
		t.Fatalf("unexpected string literal: %+v", r.Head.Object)
	}
}

func TestParseRule_BoolLiteral(t *testing.T) {
	input := `(?x ex:active true) .`
	r, err := ParseRule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Head.Object.Kind != TermLiteral || r.Head.Object.Value != "true" {
		t.Fatalf("unexpected bool literal: %+v", r.Head.Object)
	}
}

func TestParseRule_InvalidSyntax(t *testing.T) {
	badInputs := []string{
		``,
		`(?x ex:p)`,         // missing object
		`(?x ex:p ?y)`,      // missing period
		`(?x ex:p ?y) :- .`, // empty body
		`:- (?x ex:p ?y) .`, // missing head
	}
	for _, input := range badInputs {
		_, err := ParseRule(input)
		if err == nil {
			t.Errorf("expected error for input %q, got nil", input)
		}
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// ParseRuleSet tests
// ──────────────────────────────────────────────────────────────────────────────

func TestParseRuleSet_Empty(t *testing.T) {
	rs, err := ParseRuleSet(``)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rs.Rules) != 0 {
		t.Fatalf("expected 0 rules, got %d", len(rs.Rules))
	}
	if len(rs.Prefixes) != 0 {
		t.Fatalf("expected 0 prefixes, got %d", len(rs.Prefixes))
	}
}

func TestParseRuleSet_PrefixesOnly(t *testing.T) {
	input := `
PREFIX ex:  <http://example.com/>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>
`
	rs, err := ParseRuleSet(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rs.Prefixes) != 2 {
		t.Fatalf("expected 2 prefixes, got %d", len(rs.Prefixes))
	}
	if rs.Prefixes["ex:"] != "http://example.com/" {
		t.Fatalf("unexpected ex: prefix: %q", rs.Prefixes["ex:"])
	}
	if rs.Prefixes["rdf:"] != "http://www.w3.org/1999/02/22-rdf-syntax-ns#" {
		t.Fatalf("unexpected rdf: prefix: %q", rs.Prefixes["rdf:"])
	}
}

func TestParseRuleSet_PrefixesAndRules(t *testing.T) {
	input := `
PREFIX ex:  <http://example.com/>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

(?x ex:childOf ?y) :- (?y ex:fatherOf ?x) .
(?x ex:childOf ?y) :- (?y ex:motherOf ?x) .
`
	rs, err := ParseRuleSet(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rs.Prefixes) != 2 {
		t.Fatalf("expected 2 prefixes, got %d", len(rs.Prefixes))
	}
	if len(rs.Rules) != 2 {
		t.Fatalf("expected 2 rules, got %d", len(rs.Rules))
	}
}

func TestParseRuleSet_Comments(t *testing.T) {
	input := `
# This is a comment
PREFIX ex: <http://example.com/>
// Another comment
(?x ex:p ?y) .
% Yet another comment style
(?a ex:q ?b) :- (?a ex:r ?b) .
`
	rs, err := ParseRuleSet(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rs.Rules) != 2 {
		t.Fatalf("expected 2 rules, got %d", len(rs.Rules))
	}
}

func TestParseRuleSet_FullProgram(t *testing.T) {
	input := `
PREFIX ex:  <http://example.com/>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# Facts
(?x rdf:type ex:Person) .

# Simple rule
(?x ex:childOf ?y) :- (?y ex:fatherOf ?x) .

# Recursive rule
(?a ex:ancestorOf ?b) :- (?a ex:parentOf ?b) .
(?a ex:ancestorOf ?b) :- (?a ex:ancestorOf ?c), (?c ex:ancestorOf ?b) .

# Negation as failure
(?x ex:orphan ?x) :-
    (?x rdf:type ex:Person),
    NOT { (?y ex:parentOf ?x) } .
`
	rs, err := ParseRuleSet(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rs.Prefixes) != 2 {
		t.Fatalf("expected 2 prefixes, got %d", len(rs.Prefixes))
	}
	if len(rs.Rules) != 5 {
		t.Fatalf("expected 5 rules, got %d", len(rs.Rules))
	}

	// First rule is a fact
	if !rs.Rules[0].IsFact() {
		t.Fatal("first rule should be a fact")
	}
	// Last rule has negation
	last := rs.Rules[4]
	if last.Body.len() != 2 {
		t.Fatalf("last rule: expected 2 body elements, got %d", last.Body.len())
	}
	if last.Body.NegatedAtoms[0].Kind != AtomTriple {
		t.Fatal("last rule body[1]: expected BodyNegation")
	}
}

func TestParseRuleSet_MixedAtomStyles(t *testing.T) {
	input := `
PREFIX ex: <http://example.com/>

(?x ex:p ?y) :- (?x ex:q ?y) .
ex:compute(?x, ?y) :- (?x ex:input ?y) .
`
	rs, err := ParseRuleSet(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rs.Rules) != 2 {
		t.Fatalf("expected 2 rules, got %d", len(rs.Rules))
	}
	if rs.Rules[0].Head.Kind != AtomTriple {
		t.Fatal("rule[0] head should be AtomTriple")
	}
	if rs.Rules[1].Head.Kind != AtomGeneral {
		t.Fatal("rule[1] head should be AtomGeneral")
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// Roundtrip (parse → String → parse)
// ──────────────────────────────────────────────────────────────────────────────

func TestRoundtrip_Rule(t *testing.T) {
	inputs := []string{
		`(?x ex:childOf ?y) .`,
		`(?x ex:childOf ?y) :- (?y ex:fatherOf ?x) .`,
		`(?a ex:ancestorOf ?b) :- (?a ex:ancestorOf ?c), (?c ex:ancestorOf ?b) .`,
	}
	for _, input := range inputs {
		r1, err := ParseRule(input)
		if err != nil {
			t.Fatalf("parse1 %q: %v", input, err)
		}
		serialised := r1.String()
		r2, err := ParseRule(serialised)
		if err != nil {
			t.Fatalf("parse2 %q: %v", serialised, err)
		}
		if r1.String() != r2.String() {
			t.Fatalf("roundtrip mismatch:\n  got:  %s\n  want: %s", r2.String(), r1.String())
		}
	}
}

func TestRoundtrip_RuleSet(t *testing.T) {
	input := `
PREFIX ex:  <http://example.com/>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

(?x ex:childOf ?y) :- (?y ex:fatherOf ?x) .
(?a ex:ancestorOf ?b) :- (?a ex:parentOf ?b) .
(?a ex:ancestorOf ?b) :- (?a ex:ancestorOf ?c), (?c ex:ancestorOf ?b) .
`
	rs1, err := ParseRuleSet(input)
	if err != nil {
		t.Fatalf("parse1: %v", err)
	}
	serialised := rs1.String()
	rs2, err := ParseRuleSet(serialised)
	if err != nil {
		t.Fatalf("parse2: %v", serialised)
	}
	if len(rs1.Rules) != len(rs2.Rules) {
		t.Fatalf("roundtrip rule count mismatch: %d vs %d", len(rs1.Rules), len(rs2.Rules))
	}
	if len(rs1.Prefixes) != len(rs2.Prefixes) {
		t.Fatalf("roundtrip prefix count mismatch: %d vs %d", len(rs1.Prefixes), len(rs2.Prefixes))
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// String() representation tests
// ──────────────────────────────────────────────────────────────────────────────

func TestString_RuleTerm(t *testing.T) {
	tests := []struct {
		term RuleTerm
		want string
	}{
		{RuleTerm{Kind: TermVariable, Value: "x"}, "?x"},
		{RuleTerm{Kind: TermIRI, Value: "ex:foo"}, "ex:foo"},
		{RuleTerm{Kind: TermIRI, Value: "<http://example.com/>"}, "<http://example.com/>"},
		{RuleTerm{Kind: TermLiteral, Value: "42"}, "42"},
		{RuleTerm{Kind: TermLiteral, Value: `"hello"`}, `"hello"`},
	}
	for _, tt := range tests {
		got := tt.term.String()
		if got != tt.want {
			t.Errorf("RuleTerm.String() = %q, want %q", got, tt.want)
		}
	}
}

// func TestString_BodyNegation(t *testing.T) {
// 	b := RuleBody{
// 		Kind: BodyNegation,
// 		NegatedAtoms: []RuleAtom{
// 			{Kind: AtomTriple, Subject: RuleTerm{Kind: TermVariable, Value: "x"}, Predicate: RuleTerm{Kind: TermIRI, Value: "ex:p"}, Object: RuleTerm{Kind: TermVariable, Value: "y"}},
// 		},
// 	}
// 	got := b.String()
// 	if !strings.Contains(got, "NOT") || !strings.Contains(got, "(?x ex:p ?y)") {
// 		t.Fatalf("unexpected negation string: %s", got)
// 	}
// }

func TestString_RuleSetPrefixOrder(t *testing.T) {
	rs := RuleSet{
		Prefixes: map[string]string{
			"z:":   "http://z.example.com/",
			"a:":   "http://a.example.com/",
			"mid:": "http://mid.example.com/",
		},
	}
	s := rs.String()
	aIdx := strings.Index(s, "PREFIX a:")
	midIdx := strings.Index(s, "PREFIX mid:")
	zIdx := strings.Index(s, "PREFIX z:")
	if aIdx > midIdx || midIdx > zIdx {
		t.Fatalf("prefixes not sorted: a=%d mid=%d z=%d", aIdx, midIdx, zIdx)
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// Edge cases
// ──────────────────────────────────────────────────────────────────────────────

func TestParseRuleSet_OnlyComments(t *testing.T) {
	input := `
# Just a comment
// Another comment
% And another
`
	rs, err := ParseRuleSet(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rs.Rules) != 0 {
		t.Fatalf("expected 0 rules, got %d", len(rs.Rules))
	}
}

func TestParseRule_FullIRIsEverywhere(t *testing.T) {
	input := `(<http://example.com/x> <http://example.com/p> <http://example.com/y>) .`
	r, err := ParseRule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Head.Subject.Kind != TermIRI || r.Head.Subject.Value != "<http://example.com/x>" {
		t.Fatalf("unexpected subject: %+v", r.Head.Subject)
	}
}

func TestParseRule_TypedLiteral(t *testing.T) {
	input := `(?x ex:hasAge "42"^^<http://www.w3.org/2001/XMLSchema#integer>) .`
	r, err := ParseRule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Head.Object.Kind != TermLiteral {
		t.Fatalf("expected TermLiteral, got %d", r.Head.Object.Kind)
	}
}

func TestParseRule_LangTagLiteral(t *testing.T) {
	input := `(?x ex:hasLabel "hello"@en) .`
	r, err := ParseRule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Head.Object.Kind != TermLiteral {
		t.Fatalf("expected TermLiteral, got %d", r.Head.Object.Kind)
	}
	if r.Head.Object.Value != `"hello"@en` {
		t.Fatalf("unexpected lang literal: %s", r.Head.Object.Value)
	}
}

func TestParseRule_GeneralAtomInBody(t *testing.T) {
	input := `(?x ex:p ?y) :- ex:check(?x, ?y, ?z) .`
	r, err := ParseRule(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Body.len() != 1 {
		t.Fatalf("expected 1 body element, got %d", r.Body.len())
	}
	if r.Body.Atoms[0].Kind != AtomGeneral {
		t.Fatal("expected general atom in body")
	}
	if len(r.Body.Atoms[0].Args) != 3 {
		t.Fatalf("expected 3 args, got %d", len(r.Body.Atoms[0].Args))
	}
}

func TestParseRuleSet_MultipleNegations(t *testing.T) {
	input := `
PREFIX ex: <http://example.com/>

(?x ex:lonely ?x) :-
    (?x ex:type ex:Person),
    NOT { (?x ex:knows ?y) },
    NOT { (?x ex:friendOf ?z) } .
`
	rs, err := ParseRuleSet(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rs.Rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(rs.Rules))
	}
	r := rs.Rules[0]
	if r.Body.len() != 3 {
		t.Fatalf("expected 3 body elements, got %d", r.Body.len())
	}
	negCount := 0
	for _, b := range r.Body.NegatedAtoms {
		if b.Kind == AtomTriple {
			negCount++
		}
	}
	if negCount != 2 {
		t.Fatalf("expected 2 negated atoms, got %d", negCount)
	}
}

func GeneralRulesTests(t *testing.T, debug bool, testInputGraph, testInputRules string, stratified bool) *ValidationReport {
	dlv = "bin/dlv"

	ep, cleanup, err := StartOxigraph(debug)
	if err != nil {
		t.Skip("oxigraph not available:", err)
		return nil
	}
	defer cleanup()

	shaclDoc, err := os.Open(testInputGraph)
	check(err)
	defer shaclDoc.Close()

	shaclRSFile, err := os.ReadFile(testInputRules)
	check(err)

	g2 := rdf.NewGraph(_sh)

	err = g2.Parse(shaclDoc, "text/turtle")
	check(err)

	prefixes = make(map[string]string) // reset
	GetNameSpace(shaclDoc)

	basename := filepath.Base(testInputGraph)
	fileName := strings.TrimSuffix(basename, filepath.Ext(basename))

	err = ep.ClearGraph("<" + _sh + fileName + ">")
	check(err)

	res := ep.Insert(g2, "<"+_sh+fileName+">", false)
	check(res)
	graphName := "<" + _sh + fileName + ">"

	parsedDoc := GetShaclDocument(g2, graphName, ep, false)
	parsedDoc.debug = false

	rs, err := ParseRuleSet(string(shaclRSFile))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	config := config{
		debug:       debug,
		omitVR:      false,
		vrOutFile:   nil,
		silent:      false,
		forceLP:     true,
		onlyLP:      false,
		onlyQueries: false,
		stratified:  stratified,
	}

	result := answerShacl(ep, parsedDoc, &rs, config)

	err = ep.ClearGraph("<" + _sh + fileName + ">")
	check(err)

	return result
}

// Aims to test a RuleSet functionality in a actual run of shawell, with
// an RDF graph as input, in addition the RuleSet
func TestParseRuleSet_IntegrationTest(t *testing.T) {

	testInputGraph := "resources/simple_SHACL_rules_tests" + "/simple_test" + ".ttl"
	testInputRules := "resources/simple_SHACL_rules_tests" + "/simple_test" + ".lp"

	actual := GeneralRulesTests(t, false, testInputGraph, testInputRules, false)

	if !actual.conforms {
		fmt.Println("The Validation Report: ", actual)
		t.Fatal("Expected SHACL Rules instances to validate, but validation failed")
	}
}

// Aims to test a RuleSet functionality in a actual run of shawell, with
// an RDF graph as input, in addition the RuleSet
func TestParseRuleSet_IntegrationTest2(t *testing.T) {

	testInputGraph := "resources/simple_SHACL_rules_tests/grades_test.ttl"
	testInputRules := "resources/simple_SHACL_rules_tests/grades_test.lp"

	actual := GeneralRulesTests(t, true, testInputGraph, testInputRules, false)

	if actual.conforms {
		fmt.Println("The Validation Report: ", actual)
		t.Fatal("Expected SHACL Rules instances to not validate, but validation passed.")
	}
}

// Verifies that stratified evaluation produces the same result as the default
// iterated mode on the simple test, using identical data with strata annotations added.
func TestParseRuleSet_IntegrationTest_Stratified(t *testing.T) {
	testInputGraph := "resources/simple_SHACL_rules_tests/simple_test_stratified.ttl"
	testInputRules := "resources/simple_SHACL_rules_tests/simple_test_stratified.lp"

	actual := GeneralRulesTests(t, false, testInputGraph, testInputRules, true)

	if !actual.conforms {
		fmt.Println("The Validation Report: ", actual)
		t.Fatal("Expected stratified evaluation to validate, but validation failed")
	}
}

// Aims to test a RuleSet functionality in a actual run of shawell, with
// an RDF graph as input, in addition the RuleSet
func TestParseRuleSet_IntegrationTest3(t *testing.T) {

	testInputGraph := "resources/simple_SHACL_rules_tests/shape_name_passing_test.ttl"
	testInputRules := "resources/simple_SHACL_rules_tests/shape_name_passing_test.lp"

	actual := GeneralRulesTests(t, true, testInputGraph, testInputRules, false)

	if !actual.conforms {
		fmt.Println("The Validation Report: ", actual)
		t.Fatal("Expected SHACL Rules instances to not validate, but validation passed.")
	}
}

// Aims to test test_case1: the hasPassed rule combined with the ActiveStudent shape,
// which expects students to have ≥3 ex:passed triples OR class year > 2010.
// ann (2008) and john (2010) violate the shape → dataset does not conform.
func TestParseRuleSet_IntegrationTest_TestCase1(t *testing.T) {
	testInputGraph := "resources/SHACL_rules_paper_test_cases/testcase_1.ttl"
	testInputRules := "resources/SHACL_rules_paper_test_cases/testcase_1.lp"

	actual := GeneralRulesTests(t, false, testInputGraph, testInputRules, false)

	if actual.conforms {
		fmt.Println("The Validation Report: ", actual)
		t.Fatal("Expected testcase_1 to not conform (ann and john violate ActiveStudent shape), but validation passed.")
	}
}

func TestParseRuleSet_IntegrationTest_TestCase2(t *testing.T) {
	testInputGraph := "resources/SHACL_rules_paper_test_cases/testcase_2.ttl"
	testInputRules := "resources/SHACL_rules_paper_test_cases/testcase_2.lp"

	actual := GeneralRulesTests(t, true, testInputGraph, testInputRules, false)

	if actual.conforms {
		fmt.Println("The Validation Report: ", actual)
		t.Fatal("Expected testcase_2 to not conform (john's enrollment to ml301 violates ValidEnrollment shape), but validation passed.")
	}
}

func TestParseRuleSet_IntegrationTest_TestCase3(t *testing.T) {
	testInputGraph := "resources/SHACL_rules_paper_test_cases/testcase_3.ttl"
	testInputRules := "resources/SHACL_rules_paper_test_cases/testcase_3.lp"

	actual := GeneralRulesTests(t, true, testInputGraph, testInputRules, false)

	if actual.conforms {
		fmt.Println("The Validation Report: ", actual)
		t.Fatal("Expected testcase_3 to not conform (since cs101 does not conform to FlagshipCourse), but validation passed.")
	}
}

func TestParseRuleSet_IntegrationTest_TestCase4(t *testing.T) {
	testInputGraph := "resources/SHACL_rules_paper_test_cases/testcase_4.ttl"
	testInputRules := "resources/SHACL_rules_paper_test_cases/testcase_4.lp"

	actual := GeneralRulesTests(t, true, testInputGraph, testInputRules, false)

	if actual.conforms {
		fmt.Println("The Validation Report: ", actual)
		t.Fatal("Expected testcase_4 to not conform (insert reason here), but validation passed.")
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// Benchmarks
// ──────────────────────────────────────────────────────────────────────────────

func BenchmarkParseRule_Simple(b *testing.B) {
	input := `(?x ex:childOf ?y) :- (?y ex:fatherOf ?x) .`
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := ParseRule(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseRule_WithNegation(b *testing.B) {
	input := `(?x ex:hasName ?x) :- (?x rdf:type ex:Person), NOT { (?x ex:hasName ?n) } .`
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := ParseRule(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseRuleSet_Small(b *testing.B) {
	input := `
PREFIX ex:  <http://example.com/>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

(?x ex:childOf ?y) :- (?y ex:fatherOf ?x) .
(?x ex:childOf ?y) :- (?y ex:motherOf ?x) .
(?a ex:ancestorOf ?b) :- (?a ex:parentOf ?b) .
(?a ex:ancestorOf ?b) :- (?a ex:ancestorOf ?c), (?c ex:ancestorOf ?b) .
`
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := ParseRuleSet(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseRuleSet_Large(b *testing.B) {
	// Build a larger program with many rules to measure scaling.
	var sb strings.Builder
	sb.WriteString("PREFIX ex: <http://example.com/>\n\n")
	for i := 0; i < 50; i++ {
		sb.WriteString("(?x ex:p ?y) :- (?y ex:q ?x) .\n")
	}
	for i := 0; i < 25; i++ {
		sb.WriteString("ex:r(?x, ?y) :- (?x ex:s ?z), NOT { (?z ex:t ?y) } .\n")
	}
	input := sb.String()

	fmt.Print("Input rule set:\n", input)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, err := ParseRuleSet(input)
		if err != nil || len(s.Rules) != 75 {
			b.Fatal(err)
		}
	}
}
