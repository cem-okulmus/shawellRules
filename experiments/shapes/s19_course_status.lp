PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# An unstratifiable negation cycle: a course is cancelled unless it is
# active, and it is active (when someone takes it) unless it is
# cancelled. Well-founded semantics assigns: courses without enrolled
# students -> definitely cancelled (ex:active has no support); courses
# with students -> both flags undefined. Only the definite ex:cancelled
# facts become target edges for the shape.
(?c ex:cancelled ?c) :-
    (?c rdf:type ub:Course),
    NOT { (?c ex:active ?c) } .

(?c ex:active ?c) :-
    (?c rdf:type ub:Course),
    (?s ub:takesCourse ?c),
    NOT { (?c ex:cancelled ?c) } .
