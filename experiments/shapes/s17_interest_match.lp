PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>

# Implicit target with a literal equality constraint: only researchers
# whose interest is exactly "Research12". The comparison filters the
# binding of ?i against a constant literal -- a value-conditioned
# target definition.
[1] (?x ex:inFocusArea ?x) :-
    (?x ub:researchInterest ?i),
    ?i = "Research12" .
