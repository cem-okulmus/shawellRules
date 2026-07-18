PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# Implicit target: the union of three conditions -- two class
# memberships and one structural property (having an advisor). Rules
# with the same head act as a disjunctive target definition, which no
# single SHACL target declaration can express.
[1] (?x ex:supported ?x) :- (?x rdf:type ub:ResearchAssistant) .
[1] (?x ex:supported ?x) :- (?x rdf:type ub:TeachingAssistant) .
[1] (?x ex:supported ?x) :- (?x ub:advisor ?a) .
