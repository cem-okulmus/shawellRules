package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	rdf "github.com/cem-okulmus/rdf2go-1"

	"golang.org/x/exp/constraints"

	"github.com/knakk/sparql"
)

// SortedGeneric returns the intersection of two sorted slices a and b.
// The result contains only elements that appear in both slices.
// Both input slices must be sorted in ascending order.
func SortedGeneric[T constraints.Ordered](a []T, b []T) []T {
	set := make([]T, 0)

	for _, v := range a {
		idx := sort.Search(len(b), func(i int) bool {
			return b[i] >= v
		})
		if idx < len(b) && b[idx] == v {
			set = append(set, v)
		}
	}

	return set
}

type endpoint interface {
	Answer(ns Shape, target []SparqlQueryFlat) Table[rdf.Term]
	Query(s SparqlQuery) Table[rdf.Term]
	QueryFlat(s SparqlQueryFlat) Table[rdf.Term]
	QueryString(s string) Table[rdf.Term]
	Insert(input *rdf.Graph, fromGraph string) error
	InsertAdd(input *rdf.Graph, fromGraph string) error
	ClearGraph(fromGraph string) error
	GetGraph() string
}

type SparqlEndpoint struct {
	repo           *sparql.Repo
	repoUpdate     *sparql.Repo
	fromGraph      string
	debug          bool
	updateEndpoint bool
}

// GetSparqlEndpoint creates and returns a new SparqlEndpoint connected to a SPARQL repository.
// Parameters:
//   - address: the URL of the SPARQL query endpoint
//   - updateAddr: the URL of the SPARQL update endpoint (only used if update is true)
//   - username: optional username for digest authentication
//   - password: optional password for digest authentication
//   - debug: enables debug output
//   - update: if true, enables write operations via UpdateEndpoint
//   - graph: the named graph URI to use for all queries
func GetSparqlEndpoint(address, updateAddr, username, password string, debug, update bool, graph string) *SparqlEndpoint {
	repo, err := sparql.NewRepo(address,
		sparql.DigestAuth(username, password),
		sparql.Timeout(time.Second*600),
	)
	check(err)

	var repoUpdate *sparql.Repo

	if update {
		repoUpdate, err = sparql.NewRepo(updateAddr,
			sparql.DigestAuth(username, password),
			sparql.Timeout(time.Second*600),
		)
		check(err)
	}

	return &SparqlEndpoint{
		repo:           repo,
		repoUpdate:     repoUpdate,
		debug:          debug,
		updateEndpoint: update,
		fromGraph:      graph,
	}
}

// GetGraph returns the named graph URI currently associated with this endpoint.
func (s *SparqlEndpoint) GetGraph() string { return s.fromGraph }

// ClearGraph clears all triples from the specified named graph on the SPARQL endpoint.
// If fromGraph is empty, returns an error.
func (s *SparqlEndpoint) ClearGraph(fromGraph string) (out error) {
	if fromGraph == "" {
		out = errors.New("need to provide a graph for the Clear command")
		return out
	}

	if s.updateEndpoint {
		out = s.repoUpdate.Update(fmt.Sprintf("DROP SILENT GRAPH %s", fromGraph))
	} else {
		_, out = s.repo.Query(fmt.Sprintf("DROP SILENT GRAPH %s", fromGraph))
	}

	return out
}

// Inserts an RDF graph into the SPARQL endpoint under a specified named graph.
// If no fromGraph is specified, uses the endpoint's default graph.
// Clears the target graph before insertion to ensure a clean state.
// Returns an error if the insertion fails.
func (s *SparqlEndpoint) Insert(input *rdf.Graph, fromGraph string) (out error) {
	// extract graph name (this assumes we only use this for W3C test suites w/ fixed format)

	if fromGraph != "" {
		s.fromGraph = fromGraph
	}

	// clear graph first

	// fmt.Println("Attempting clear: ", s.fromGraph)
	err := s.ClearGraph(s.fromGraph)
	if err != nil {
		return err
	}
	// fmt.Println("Passed Clear")

	var sb strings.Builder

	for k, v := range prefixes {
		sb.WriteString("PREFIX " + k + " <" + v + ">\n")
	}

	sb.WriteString("INSERT  DATA { \n")

	sb.WriteString(fmt.Sprint("GRAPH ", s.fromGraph, " { \n"))

	for triple := range input.IterTriples() {
		sb.WriteString(fmt.Sprint(triple.Subject, " ", triple.Predicate, " ", triple.Object, ". \n"))
	}

	sb.WriteString("} \n }")

	insertString := sb.String()

	// fmt.Println(de)
	if s.debug {
		fmt.Println("INSERT String \n ", insertString)
	}

	if s.updateEndpoint {
		err = s.repoUpdate.Update(insertString)
	} else {
		_, err = s.repo.Query(insertString)
	}

	if err != nil {
		out = err
	} else {
		out = nil
	}

	return out
}

// InsertAdd adds triples from an RDF graph into the specified named graph without
// clearing it first, preserving any existing triples. Used for consequence insertion
// where original data must remain intact.
func (s *SparqlEndpoint) InsertAdd(input *rdf.Graph, fromGraph string) (out error) {
	if fromGraph != "" {
		s.fromGraph = fromGraph
	}

	var sb strings.Builder

	for k, v := range prefixes {
		sb.WriteString("PREFIX " + k + " <" + v + ">\n")
	}

	sb.WriteString("INSERT  DATA { \n")
	sb.WriteString(fmt.Sprint("GRAPH ", s.fromGraph, " { \n"))

	for triple := range input.IterTriples() {
		sb.WriteString(fmt.Sprint(triple.Subject, " ", triple.Predicate, " ", triple.Object, ". \n"))
	}

	sb.WriteString("} \n }")

	insertString := sb.String()

	if s.debug {
		fmt.Println("INSERT (add) String \n ", insertString)
	}

	if s.updateEndpoint {
		err := s.repoUpdate.Update(insertString)
		out = err
	} else {
		_, err := s.repo.Query(insertString)
		out = err
	}

	return out
}

// Answer executes shape validation queries against the endpoint for a given shape.
// Queries are executed for each target expression, and results are merged together.
// Results are grouped with the first column (subject) as the key.
// Returns a grouped table with the query results.
func (s *SparqlEndpoint) Answer(ns Shape, targets []SparqlQueryFlat) Table[rdf.Term] {
	var out Table[rdf.Term]

	// repeat this for each individual target, and collect the results
	for i := range targets {
		query := ns.ToSparql(s.fromGraph, targets[i])

		if s.debug {
			fmt.Println("Answer query:  \n", query)
		}

		// fmt.Print("adding the query ", query.String())
		QueryStore = append(QueryStore, query.String())
		res, err := s.repo.Query(query.String())
		if err != nil {
			fmt.Println("Query in question:\n ", query)
			panic(err)
		}

		tmp := GetTable(res)

		if s.debug {
			fmt.Println("Output : \n, ", tmp)
		}

		if out == nil {
			out = tmp
		} else {
			err := out.Merge(tmp)
			check(err)
		}
	}

	tmp := GetGroupedTable(out)
	if s.debug {
		fmt.Println("Output Final : \n, ", tmp)
	}

	return tmp
}

// Query executes a SPARQL SELECT query against the endpoint and returns the result as a table.
func (s *SparqlEndpoint) Query(query SparqlQuery) Table[rdf.Term] {
	// query := ns.ToSparql()
	res, err := s.repo.Query(query.String())
	if err != nil {
		fmt.Println("Query in question:\n ", query.String())
		panic(err)
	}

	if s.debug {
		fmt.Println("Query:  \n", query)
	}

	out := GetTable(res)

	if s.debug {
		fmt.Println("Output: \n, ", out)
	}

	// out.query = query
	return out
}

// QueryFlat executes a flat SPARQL query (without aggregation or grouping) against the endpoint.
// Used for target expression queries that must not produce grouped results.
func (s *SparqlEndpoint) QueryFlat(query SparqlQueryFlat) Table[rdf.Term] {
	// query := ns.ToSparql()
	res, err := s.repo.Query(query.String())
	if err != nil {
		fmt.Println("Query in question:\n ", query.String())
		panic(err)
	}
	if s.debug {
		fmt.Println("QueryFlat:  \n", query)
	}

	out := GetTable(res)

	if s.debug {
		fmt.Println("Output: \n, ", out)
	}

	// out.query = query
	return out
}

// QueryString executes an arbitrary SPARQL query string against the endpoint and returns results as a table.
func (s *SparqlEndpoint) QueryString(query string) Table[rdf.Term] {
	// query := ns.ToSparql()
	res, err := s.repo.Query(query)
	if err != nil {
		fmt.Println("Query in question:\n ", query)
		panic(err)
	}
	out := GetTable(res)

	if s.debug {
		fmt.Println("Output: \n, ", out)
	}

	return out
}
