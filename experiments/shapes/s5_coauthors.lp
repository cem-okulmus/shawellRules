PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>

# Implicit target: pairs of distinct co-authors, joined through a shared
# publication. Not expressible as a SHACL target (targets are unary; there
# is no way to join two people through a common publication, let alone
# require them to be distinct).
[1] (?a ex:coAuthorWith ?b) :-
    (?p ub:publicationAuthor ?a),
    (?p ub:publicationAuthor ?b),
    ?a != ?b .
