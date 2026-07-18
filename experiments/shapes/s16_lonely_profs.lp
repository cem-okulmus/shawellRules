PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# Stratum 1: positive flag discharging the variable negated later
# (DLV safety, cf. s2/s4).
[1] (?p ex:advisesSomeone ?p) :- (?s ub:advisor ?p) .

# Stratum 2: faculty advising nobody -- negation over stratum 1's flag.
[2] (?p ex:lonelyProf ?p) :-
    (?p ub:worksFor ?d),
    NOT { (?p ex:advisesSomeone ?p) } .

# Stratum 3: lift to the department -- a join over stratum 2's result,
# so it must run after the negation has settled.
[3] (?d ex:hasLonely ?d) :-
    (?p ex:lonelyProf ?p),
    (?p ub:worksFor ?d) .
