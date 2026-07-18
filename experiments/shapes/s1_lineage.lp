PREFIX ub: <http://www.lehigh.edu/~zhp2/2004/0401/univ-bench.owl#>
PREFIX ex: <http://example.org/lubm-bench#>

# Transitive closure of the organizational hierarchy (recursion via rules).
[1] (?x ex:partOfOrg ?y) :- (?x ub:subOrganizationOf ?y) .
[1] (?x ex:partOfOrg ?y) :- (?x ex:partOfOrg ?z), (?z ub:subOrganizationOf ?y) .
