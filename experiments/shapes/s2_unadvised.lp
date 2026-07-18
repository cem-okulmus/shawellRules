PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# DLV requires every variable in a NOT {} block to also appear in a
# positive body atom of the same rule. So we first flag advisedness with a
# reflexive triple (existentially discharging the advisor variable), then
# negate that flag -- rather than negating ub:advisor directly.
[1] (?x ex:hasAdvisor ?x) :- (?x ub:advisor ?y) .

# Flag undergraduates with no recorded advisor (orphan-style negation, cf.
# README example). Not every UndergraduateStudent in LUBM data gets an
# advisor assigned, so this produces a real, sizeable candidate set.
[2] (?x ex:unadvised ?x) :-
    (?x rdf:type ub:UndergraduateStudent),
    NOT { (?x ex:hasAdvisor ?x) } .
