PREFIX ex: <http://datashapes.org/sh/tests/core/complex/personexample.test#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#> 
PREFIX sh: <http://www.w3.org/ns/shacl#> 
PREFIX xsd: <http://www.w3.org/2001/XMLSchema#> 


# I translated the (to me) ambigious "instance(E,C)" to something that matches my interpretation of the data
(?s ex:hasPassed ?c) :- (?s rdf:type ex:Student),  (?s ex:enrolledIn ?e),  (?e ex:grade "passed"),  (?e ex:course ?c), (?c rdf:type ex:Course)   .