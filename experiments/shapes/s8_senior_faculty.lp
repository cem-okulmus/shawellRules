PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# Implicit target: faculty teaching at least one graduate course.
# sh:targetSubjectsOf ub:teacherOf cannot restrict the *class* of the
# taught course; the rule filters the target by joining on the course's
# rdf:type.
[1] (?x ex:seniorFaculty ?x) :-
    (?x ub:teacherOf ?c),
    (?c rdf:type ub:GraduateCourse) .
