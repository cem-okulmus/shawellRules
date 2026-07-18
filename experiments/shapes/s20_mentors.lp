PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>

# Graph completion: advisor relationships kept inside the student's own
# department (triangle join: the advisor must work for the department
# the student is a member of). The mutually recursive shapes in
# s20_mentors.ttl then validate over the derived edge.
[1] (?s ex:mentorLink ?a) :-
    (?s ub:advisor ?a),
    (?s ub:memberOf ?d),
    (?a ub:worksFor ?d) .
