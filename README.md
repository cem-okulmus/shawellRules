# shaWellRules



A validator for SHACL using Well-founded semantics.
Experimental support for extensions of SHACL with so-called rule sets.  The syntax for the rule sets that this tool accepts is explained by example below.

## Contents

- [Usage](#usage)
- [Flags](#flags)
- [How to Build](#how-to-build)
- [Using DLV to evaluate recursive SHACL and SHACL with rule sets](#using-dlv-to-evaluate-recursive-shacl)
- [Using Oxigraph as a SPARQL endpoint](#using-oxigraph-as-a-sparql-endpoint)
- [Rule Set Syntax](#rule-set-syntax)


## Usage

When running against a given RDF dataset with constraints:

```
./shawellRules --shaclDoc <location to a SHACL document, in Turtle format> --ruleSet <location to a SHACL ruleset>
```


When running against a given SPARQL endpoint, with an external SHACL document:

```
./shawellRules --endpoint <URL to a Sparql endpoint> --shaclDoc <location to a SHACL document, in Turtle format> --ruleSet <location to a SHACL ruleset>
```

## Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--endpoint` | `-e` | The URL to a SPARQL endpoint. |
| `--endpointUpdate` | `-E` | The URL to a SPARQL endpoint used for updating the data. |
| `--local` | `-l` | Start a local in-memory Oxigraph SPARQL server. Requires `--dataIncluded`. |
| `--shaclDoc` | `-s` | The file path to a SHACL document. |
| `--dlv` | `-d` | The location of the DLV binary used to evaluate recursive SHACL. |
| `--dataIncluded` | `-i` | Set this if the SHACL document also contains the data to be checked. |
| `--user` | `-u` | The username needed to access the endpoint. |
| `--password` | `-p` | The password needed to access the endpoint. |
| `--debug` | `-D` | Activate debugging features. |
| `--silent` | `-S` | Completely suppress any stdio output. |
| `--poseTestQuery` | `-q` | A query to run and return the results. Used for testing/debug purposes. |
| `--omitVR` | `-o` | Omit outputting the Validation Report. |
| `--outputVR` | `-O` | A filepath used to export the Validation Report in Turtle notation. |
| `--forceLP` | `-f` | Force the translation into logic programs. |
| `--ruleSet` | `-r` | The file path to a set of SHACL rules. |
| `--stratified` | `-T` | Use stratified evaluation: each rule and shape must carry a `[N]/sw:stratum` annotation; strata are evaluated in order 1..N instead of iterating to fixpoint. |
| `--demoOutputLP` | `-L` | Output only the produced logic programs. |
| `--demoOutputQueries` | `-Q` | Output only the produced SPARQL queries. |
| `--completion` | `-c` | Output a shell completion setup script and exit. Choices: `bash`, `zsh`, `fish`. |

## How to Build
Install Go on your system. Installation files for Linux, macOS and Windows can be found [here](https://go.dev/dl/). Then simply run:
 
```
go build
```  

There is an included script to automatically download the needed binaries. If the user wishes to download the needed binaries themselves, for example to use a different version, it's explained below how to do so.


## Using DLV to evaluate recursive SHACL and SHACL with rule sets
Currently, this tool uses the solver DLV to compute well-founded models in the presence of recursion and/or rule sets. The most recent versions of DLV can be found [here](https://dlv.demacs.unical.it/home), if one wishes to download it manually, otherwise the tool can also do so when it detects a missing binary. The tool expects by default that the binary to dlv is present in a local "bin/" subfolder and simply named "dlv". This can be overridden via the optional `--dlv` flag, which expects the location to a DLV binary.


## Using Oxigraph as a SPARQL endpoint

[Oxigraph](https://github.com/oxigraph/oxigraph) is a lightweight, self-contained SPARQL 1.1 triple store that can be used in place of a SPARQL endpoint (this tool has been tested against such as GraphDB, but in theory works on any SPARQL endpoint).

### Manually Downloading Oxigraph

Pre-built binaries are available on the [Oxigraph releases page](https://github.com/oxigraph/oxigraph/releases). Download the binary that matches your platform (e.g. `oxigraph_linux_x86_64` on 64-bit Linux) and place it under `bin/oxigraph`:

```bash
# Example for Linux x86-64 — adjust the version and filename for your platform
VERSION=0.5.7
curl -L "https://github.com/oxigraph/oxigraph/releases/download/v${VERSION}/oxigraph_linux_x86_64" \
     -o bin/oxigraph
chmod +x bin/oxigraph
```

The tool also accepts an `oxigraph` binary anywhere on your `PATH`, so a system-wide install works equally well. Manually downloading is optional, since the tool, as with dlv, can detect when the oxigraph binary is missing (or not in the right directory and name), and initiate the script to download all missing binaries automatically.

#### Manual mode: external Oxigraph server

If you want to keep the store running between invocations, start Oxigraph manually first:

```bash
bin/oxigraph serve --location /tmp/oxigraph-data --bind 127.0.0.1:7878
```

Then point shaWell at its endpoints:

```bash
./shawellRules \
  --endpoint http://127.0.0.1:7878/query \
  --endpointUpdate http://127.0.0.1:7878/update \
  --shaclDoc <path/to/document.ttl>
```

## Rule Set Syntax

A rule set is a plain-text file (conventionally `.lp`) containing optional prefix declarations followed by one or more inference rules. Rules cause shaWell to derive new RDF triples, which are then inserted into the data graph and re-validated. By default this process iterates to a fixpoint; with `--stratified` the rules are evaluated in explicitly ordered strata instead.

### Prefix Declarations

Namespace prefixes follow the SPARQL/Turtle convention and may appear anywhere before the rules that use them.

```
PREFIX ex:  <http://example.com/>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>
```

### Rules

Each rule ends with a period (`.`). A rule with no body is a **fact** — a ground triple asserted unconditionally:

```
(ex:a ex:childOf ex:b) .
```

A rule with a body uses `:-` to separate head from body. The body is a comma-separated list of atoms:

```
(?x ex:childOf ?y) :- (?y ex:fatherOf ?x) .
```

### Atom Types

Two kinds of atoms can appear in both rule heads and rule bodies and can be freely mixed in the same rule.

**Triple atoms** encode an RDF triple `(subject predicate object)`.  Predicates in atom triple must be constants. Given a graph, shawellRules will extract all needed facts for the evaluation of atom triples. *Atom triples in the head of rules will produce new edges to extend the graph*.   Parentheses are optional:

```
(?s ex:path ?o)      # parenthesised form (preferred)
?s ex:path ?o        # bare form
```

The object position may be a variable (`?name`), an IRI, either in full (`<http://...>`) or prefixed form (`prefix:local`), or a literal (string `"..."`, number, or boolean). The predicate position can only be an IRI, and the subject position can be a variable or an IRI.

**General atoms** use a functor-style notation `predicate(arg1, arg2, ...)`. General atoms are intended to allow higher-arity atoms in the rule set, meaning that they and can carry any number of arguments:

```
ex:GoodGrade(?e)             # unary – shape membership test
ex:compute(?x, ?y, ?z)       # higher-arity
```

When the predicate IRI matches a named shape in the shapes document, a general atom acts as a *shape membership test*: it holds for every node that satisfies that shape. This lets rules read the results of SHACL validation directly.

Both atom types can be mixed freely in the same body:

```
PREFIX ex: <http://example.com/>

(?e ex:hasPassed ?c) :-
    (?e ex:student ?s),       # triple atom
    (?e ex:course  ?c),       # triple atom
    (?e ex:grade   "passed"), # triple atom
    ex:GoodGrade(?e) .        # general atom – ?e must satisfy ex:GoodGrade
```

### Comparison Constraints

In addition to atoms, the body may contain **equality** (`=`) and **inequality** (`!=`) constraints between any two terms (variables, IRIs, or literals), separated by commas like any other body element:

```
# Fire only when two variables are bound to different values
(?x ex:hasDifferentValue ?y) :-
    (?x ex:p ?z),
    (?y ex:q ?w),
    ?w != ?z .

# Filter by matching a variable against a literal
(?x ex:isActive ?x) :-
    (?x ex:status ?z),
    ?z = "active" .
```

Both operands of a comparison must be bound by at least one positive body atom. A variable that appears *only* in a comparison and nowhere else in the body is unsafe and will be rejected by the evaluator.

### Negation

The body may contain one or more `NOT { ... }` blocks. The atoms inside must all be *false* for the rule to fire:

```
(?x ex:orphan ?x) :-
    (?x rdf:type ex:Person),
    (?y rdf:type ex:Person),
    NOT { (?y ex:parentOf ?x) } .
```

Note that variables occurring in negated atoms must also occur at least once in a positive body atom, otherwise a safety error will be triggered by DLV.

### Comments

Line comments may use `#`, `//`, or `%`:

```
# This is a comment
// So is this
% And this
```

### Stratified Evaluation

When `--stratified` is used, every rule must carry a stratum annotation `[N]` (a positive integer) immediately before its head. Rules in stratum 1 are evaluated first, rules in stratum 2 next, and so on. Each stratum runs to completion before the next begins.

```
PREFIX ex: <http://example.com/>

[1] (?x ex:p ?y) :- (?x ex:ssn ?y), NOT { (?x ex:t ?y) } .
[2] (?x ex:q ?y) :- (?x ex:p ?y) .
```

Without `--stratified`, rule evaluation iterates to a global fixpoint and stratum annotations are ignored.

### Complete Example

```
PREFIX ex:  <http://example.com/>
PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>

# Derive ancestry transitively
(?a ex:ancestorOf ?b) :- (?a ex:parentOf ?b) .
(?a ex:ancestorOf ?b) :- (?a ex:ancestorOf ?c), (?c ex:ancestorOf ?b) .

# Mark anyone without a recorded parent, and satisfying someProperty, as an orphan
(?x ex:orphan ?x) :-
    (?x rdf:type ex:Person),
    (?y rdf:type ex:Person),
    ex:someProperty(?x),
    NOT { (?y ex:parentOf ?x) } .
```
