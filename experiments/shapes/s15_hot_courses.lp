PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>

# General atom: ex:BusyStudent(?s) holds for every node satisfying the
# ex:BusyStudent SHACL shape (a counting shape over ub:takesCourse).
# Every course taken by a busy student becomes a hot course -- a new
# implicit target derived from a validation result.
[1] (?c ex:hotCourse ?c) :-
    (?s ub:takesCourse ?c),
    ex:BusyStudent(?s) .
