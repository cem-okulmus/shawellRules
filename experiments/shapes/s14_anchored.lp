PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>

# Graph completion: unify employment and organisational containment into
# one derived hierarchy edge. The recursive shape in s14_anchored.ttl
# then traverses ex:orgEdge -- the recursion lives in the *shape*
# (sh:node), not in the rules, keeping the two mechanisms orthogonal.
[1] (?x ex:orgEdge ?y) :- (?x ub:worksFor ?y) .
[1] (?x ex:orgEdge ?y) :- (?x ub:subOrganizationOf ?y) .
