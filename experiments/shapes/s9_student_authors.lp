PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# Implicit target: graduate students that author at least one
# publication. Restricts the objects of ub:publicationAuthor by their
# rdf:type -- a conditional target that sh:targetObjectsOf cannot express.
[1] (?a ex:studentAuthor ?a) :-
    (?p ub:publicationAuthor ?a),
    (?a rdf:type ub:GraduateStudent) .
