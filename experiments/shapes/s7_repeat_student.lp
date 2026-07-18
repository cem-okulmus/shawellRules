PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>

# Implicit target: students taking two distinct courses from the same
# teacher. The join converges on one teacher node from two different
# course nodes, and the disequality keeps the courses distinct --
# expressible only as a rule.
[1] (?s ex:repeatStudent ?s) :-
    (?s ub:takesCourse ?c1),
    (?s ub:takesCourse ?c2),
    (?t ub:teacherOf ?c1),
    (?t ub:teacherOf ?c2),
    ?c1 != ?c2 .
