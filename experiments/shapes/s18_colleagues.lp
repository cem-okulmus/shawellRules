PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# The rule performs Graph completion, creating  senior-colleague edges for each faculty
# member and the FullProfessors working in the same department (excluding themselves). 
[1] (?x ex:hasSeniorColleague ?y) :-
    (?x ub:worksFor ?d),
    (?y ub:worksFor ?d),
    (?y rdf:type ub:FullProfessor),
    ?x != ?y .
