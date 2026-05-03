PREFIX ex: <http://datashapes.org/sh/tests/core/complex/personexample.test#>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#> 
PREFIX sh: <http://www.w3.org/ns/shacl#> 
PREFIX xsd: <http://www.w3.org/2001/XMLSchema#> 


(?e ex:hasPassed ?c) :- (?e ex:student ?s),  (?e ex:course ?c),  (?e ex:grade "passed"), ex:GoodGrade(?e).
