PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>

# ex:OverloadedFaculty(?p) holds for every node satisfying the
# ex:OverloadedFaculty SHACL shape -- a general atom reading a shape
# membership test directly into the rule body.
[1] (?d1 ex:sharesOverload ?d2) :-
    (?p1 ub:worksFor ?d1), ex:OverloadedFaculty(?p1),
    (?p2 ub:worksFor ?d2), ex:OverloadedFaculty(?p2),
    (?d1 ub:subOrganizationOf ?u), (?d2 ub:subOrganizationOf ?u),
    ?d1 != ?d2 .
