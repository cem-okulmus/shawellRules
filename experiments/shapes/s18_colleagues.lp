PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# Graph completion: the senior-colleague relation -- for each faculty
# member, the FullProfessors working in the same department (excluding
# themselves). Restricting the second join partner by class keeps the
# derived relation linear in department size (the unrestricted all-pairs
# colleague relation is quadratic and blows up the conditional-answer
# pre-pass).
[1] (?x ex:hasSeniorColleague ?y) :-
    (?x ub:worksFor ?d),
    (?y ub:worksFor ?d),
    (?y rdf:type ub:FullProfessor),
    ?x != ?y .
