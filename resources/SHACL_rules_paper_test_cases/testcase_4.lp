PREFIX ex: <http://datashapes.org/sh/tests/rules/testcase_4.test#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#> 
PREFIX sh: <http://www.w3.org/ns/shacl#> 
PREFIX xsd: <http://www.w3.org/2001/XMLSchema#> 


(?e rdf:type ex:invalidEnrollment) :- (?s ex:enrolledIn ?e),  not { ex:ValidEnrollment(?e) } .




(?s ex:hasPassed ?c) :- (?s rdf:type ex:Student),  (?s ex:enrolledIn ?e),  (?e ex:grade "passed"),  (?e ex:course ?c), (?c rdf:type ex:Course) .



(?c ex:dependsOn ?p) :- (?p ex:prereqs ?c) .
(?c ex:dependsOn ?p) :- (?m ex:prereqs ?c), (?m ex:dependsOn ?p) .
