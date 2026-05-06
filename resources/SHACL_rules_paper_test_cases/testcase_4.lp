PREFIX ex: <http://datashapes.org/sh/tests/rules/testcase_4.test#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#> 
PREFIX sh: <http://www.w3.org/ns/shacl#> 
PREFIX xsd: <http://www.w3.org/2001/XMLSchema#> 


(?e rdf:type ex:invalidEnrolment) :- (?s ex:enrolledIn ?e),  not { ex:ValidEnrollment(?e) } .
