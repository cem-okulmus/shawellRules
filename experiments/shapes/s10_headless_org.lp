PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# To ensure safety every variable in a NOT {} block to also appear in a
# positive body atom, so headship is first discharged into a reflexive
# flag before being negated (cf. s2).
[1] (?d ex:hasHead ?d) :- (?h ub:headOf ?d) .

# Implicit target via negation-as-failure: organisational units that
# nobody heads (in LUBM: every research group). SHACL targets cannot be
# conditioned on the absence of an incoming edge; this is exactly what
# rules add.
[2] (?d ex:headless ?d) :-
    (?d rdf:type ub:ResearchGroup),
    NOT { (?d ex:hasHead ?d) } .
