PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>

# Implicit target: students taking a course taught by their own advisor.
# A triangle join involving the enrolment edge and the advisor/teacherOf path
# must meet in the same course node, which SHACL paths cannot enforce
[1] (?s ex:advisedCourse ?s) :-
    (?s ub:advisor ?a),
    (?a ub:teacherOf ?c),
    (?s ub:takesCourse ?c) .
