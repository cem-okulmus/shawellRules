PREFIX ex: <http://datashapes.org/sh/tests/core/complex/personexample.test#>

[1] (?x ex:p ?y) :- (?x ex:ssn ?y), NOT { (?x ex:t ?y) } .
