PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>

# Graph completion: propagate the advisor's research interests to the
# advisee as new edges. The derived edge combines information from two
# different nodes (student and advisor) into a fresh property of the
# student -- SHACL can *check* along advisor/researchInterest, but it
# cannot materialise the combination as data for other constraints to
# count over.
[1] (?s ex:inheritedInterest ?i) :-
    (?s ub:advisor ?a),
    (?a ub:researchInterest ?i) .
