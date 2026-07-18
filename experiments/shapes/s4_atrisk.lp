PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# Stratum 1: positive-only "flag" predicates that discharge the variables
# later negated (DLV requires every variable in a NOT {} block to also
# appear positively in the same rule).
[1] (?x ex:hasAdvisor ?x) :- (?x ub:advisor ?y) .
[1] (?x ex:hasCourse ?x) :- (?x ub:takesCourse ?c) .

# Stratum 2: undergraduates with no recorded advisor (as in T2) -- depends
# on stratum 1's ex:hasAdvisor.
[2] (?x ex:unadvised ?x) :-
    (?x rdf:type ub:UndergraduateStudent),
    NOT { (?x ex:hasAdvisor ?x) } .

# Stratum 3: of those, the ones also enrolled in no course -- depends
# positively on stratum 2's ex:unadvised and negatively on stratum 1's
# ex:hasCourse, so it must run after both.
[3] (?x ex:atRisk ?x) :-
    (?x ex:unadvised ?x),
    NOT { (?x ex:hasCourse ?x) } .
