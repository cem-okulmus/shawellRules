@prefix ex: <http://datashapes.org/sh/tests/core/complex/personexample.test#> .
@prefix rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#> .
@prefix sh: <http://www.w3.org/ns/shacl#> .
@prefix xsd: <http://www.w3.org/2001/XMLSchema#> .


(?c a ex:PassedCourse) :- (?e ex:sudent ?s),  (?e ex:course ?c),  (?e ex:grade 'passed')  .
