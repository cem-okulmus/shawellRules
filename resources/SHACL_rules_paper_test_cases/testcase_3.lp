PREFIX ex: <http://datashapes.org/sh/tests/rules/testcase_3.test#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#> 
PREFIX sh: <http://www.w3.org/ns/shacl#> 
PREFIX xsd: <http://www.w3.org/2001/XMLSchema#> 


(?s ex:hasPassed ?c) :- (?s rdf:type ex:Student),  (?s ex:enrolledIn ?e),  (?e ex:grade "passed"),  (?e ex:course ?c), (?c rdf:type ex:Course) .



(?s rdf:type ex:Specialist) :- (?s rdf:type ex:Student),(?s ex:hasPassed ?c1), ex:FlagshipCourse(?c1), (?s ex:hasPassed ?c2), ex:FlagshipCourse(?c2), ?c1 != ?c2.
