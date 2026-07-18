PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>

# Graph completion: flag students that share a publication with their
# own advisor. Both authorship edges must leave the same publication
# node and the second author must be exactly the student's advisor -- a
# triangle join that no SHACL path or target can express.
[1] (?s ex:jointWork ?s) :-
    (?p ub:publicationAuthor ?s),
    (?p ub:publicationAuthor ?a),
    (?s ub:advisor ?a) .
