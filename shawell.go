// shawell - SHAcl (with) WELLfounded (semantics)
// A research prototype for validating SHACL documents under well-founded
// semantics.

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/fatih/color"
	flags "github.com/jessevdk/go-flags"

	rdf "github.com/cem-okulmus/rdf2go-1"
)

var theCount int64 // lord of all things counting

// getCount increments and returns a global counter.
// Used to generate unique identifiers throughout the validation process.
func getCount() int64 {
	theCount++
	return theCount
}

// check is a helper function that panics if the given error is not nil.
func check(e error) {
	if e != nil {
		var exitErr *exec.ExitError
		if errors.As(e, &exitErr) {
			stderr := strings.TrimSpace(string(exitErr.Stderr))
			if stderr != "" {
				panic(fmt.Sprintf("%v\nstderr:\n%s", e, stderr))
			}
		}

		panic(e)
	}
}

// decode reconstructs an rdf.Term from an encoded string produced by rewrite.
// It uses the prefix ("IRI", "Blank", "Literal") to determine the concrete type
// and looks up the original raw value in renameMap.
func decode(encoded string) rdf.Term {
	raw := renameMap[encoded]
	switch {
	case strings.HasPrefix(encoded, "iri"):
		return rdf.NewResource(raw)
	case strings.HasPrefix(encoded, "blank"):
		return rdf.NewBlankNode(raw)
	case strings.HasPrefix(encoded, "literal"):
		return rdf.NewLiteral(raw)
	case strings.HasPrefix(encoded, "term"):
		return rdf.NewLiteral(raw)
	default: // in this case, res is being used to create a new IRI from a rawValue string
		return rdf.NewResource(encoded)
	}
}

var prefixes map[string]string = make(map[string]string)

// making it easier to define proper terms
var (
	_sh   = "http://www.w3.org/ns/shacl#"
	_rdf  = "http://www.w3.org/1999/02/22-rdf-syntax-ns#"
	_rdfs = "http://www.w3.org/2000/01/rdf-schema#"
	_xsd  = "http://www.w3.org/2001/XMLSchema#"
	_sw   = "http://shawell.org/ns#"
)

// GetNameSpace parses namespace prefixes from a Turtle file and populates the global prefixes map.
// It extracts @prefix declarations and stores the mapping between abbreviations and full URIs.
// Standard RDF namespaces (sh, rdf, rdfs) are set by default.
func GetNameSpace(file *os.File) {

	// fix standard prefixes
	prefixes["sh:"] = _sh
	prefixes["rdf:"] = _rdf
	prefixes["rdfs:"] = _rdfs

	// call the Seek method first
	_, err := file.Seek(0, io.SeekStart)
	check(err)

	scanner := bufio.NewScanner(file)
	check(scanner.Err())
	validID := regexp.MustCompile(`<.*?>`)

	// iterate over each line in the file
	for scanner.Scan() {
		line := scanner.Text()
		ps := "@prefix "
		if strings.HasPrefix(line, ps) {
			abbr, _ := strings.CutPrefix(line, ps)
			getStart := 0
			abbrOut := ""
			for i, c := range abbr {
				if c == ':' {
					getStart = i
					break
				}
			}
			abbrOut = abbr[:getStart+1]
			fullPath := validID.FindString(line)
			_, ok := prefixes[abbrOut]
			if !ok {
				prefixes[abbrOut] = fullPath[1 : len(fullPath)-1]
			}
		}
	}
}

var activeDoc *ShaclDocument

// abbr abbreviates a string by replacing full namespace URIs with their registered prefixes.
// It also replaces qualified names of shapes with their abbreviated forms when available.
func abbr(in string) string {

	pairs1 := []string{
		// Angle-bracket stripping: preserve operators by listing them first (longer wins).
		" <> ", "\x01",
		">=", "\x02",
		"<=", "\x03",
		" > ", "\x04",
		" < ", "\x05",
		">", "",
		"<", "",
	}
	pairs2 := []string{
		"\x01", " <> ",
		"\x02", ">=",
		"\x03", "<=",
		"\x04", " > ",
		"\x05", " < ",
	}
	in = strings.NewReplacer(pairs2...).Replace(strings.NewReplacer(pairs1...).Replace(in))

	for k, v := range prefixes {
		in = strings.ReplaceAll(in, v, k)
	}

	if activeDoc != nil {
		for name, shape := range activeDoc.shapeNames {
			in = strings.ReplaceAll(in, shape.GetQualName(), name)
		}
	}

	return in
}

type timeComposer struct {
	times []labelTime
}

func (t timeComposer) String() string {
	var sb strings.Builder
	const padding = 4
	w := tabwriter.NewWriter(&sb, 0, 0, padding, ' ', tabwriter.TabIndent)
	var total float64
	for _, time := range t.times {
		fmt.Fprint(w, time.String(), "\n")
		total += time.time
	}
	fmt.Fprintf(w, "Total \t: %.5f ms\n", total)
	err := w.Flush()
	check(err)
	// Bold the Total line after flushing so tabwriter width calculations are unaffected.
	it := color.New(color.Bold)
	lines := strings.Split(sb.String(), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			lines[i] = it.Sprint(lines[i])
			break
		}
	}
	return strings.Join(lines, "\n")
}

type labelTime struct {
	time  float64
	label string
}

func (l labelTime) String() string {
	return fmt.Sprintf("%s \t: %.5f ms", l.label, l.time)
}

var QueryStore []string

// getConsequences compiles a given SHACL rule set into a logic program, executes it against the SPARQL endpoint
// and collects the resulting consequences as RDF triples in a graph.
//
// Parameters:
//   - ruleSet: the set of SHACL rules to compile and execute
//   - ep: the SPARQL endpoint to query for data during rule execution
//   - parsedDoc: the parsed SHACL document, used for context during compilation
//   - debug: flag to enable debug output
//   - silent: flag to suppress output
//   - shapeNames: a set of shape decorations derived by an earlier pass of SHACL evaluation
//
// Returns a graph containing the RDF triples that are consequences of applying the rules.
func getConsequences(ruleSet *RuleSet, ep *SparqlEndpoint, parsedDoc ShaclDocument, debug, silent bool, shapeNames []Table[rdf.Term]) (consequences *rdf.Graph) {
	if ruleSet == nil {
		return rdf.NewGraph(parsedDoc.fromGraph)
	}
	logNameToIRI := make(map[string]string)
	for iri, shape := range parsedDoc.shapeNames {
		logNameToIRI[shape.GetLogName()] = iri
	}
	ruleLP, tripleHeadPredicates := ruleSet.CompileIntoLP(ep, shapeNames, logNameToIRI)

	if !silent && debug {
		fmt.Println("Produced LP from rule set: ", DecodedString(ruleLP.String()))
	}

	// run ruleLP and insert the newly produced triples into the endpoint, so that they can be used during validation
	ruleTables, _ := ruleLP.Answer(debug, true)

	graph := rdf.NewGraph(parsedDoc.fromGraph)

	for _, table := range ruleTables {

		for row := range table.IterRows() {
			// check if the predicate of this answer is of the tripleHeadPredicates that were enc

			// fmt.Println("Raw value to check: ", row[0].RawValue())
			// fmt.Println("Unencoded value to check: ", reverseMap[row[0].RawValue()])

			if _, ok := tripleHeadPredicates[row[0].RawValue()]; ok {

				if len(row) != 3 {
					log.Panicln("Unexpected number of columns in rule answer! Expected 3, got ", len(row))
				}

				subject := row[1]
				predicate := row[0]
				object := row[2]

				if !silent && debug {
					fmt.Println("adding new triple: ", subject, " ", predicate, " ", object, " .")
				}

				graph.AddTriple(subject, predicate, object)
			}
		}
	}

	return graph
}

// answerShacl performs SHACL validation on a parsed SHACL document against a SPARQL endpoint
// using well-founded semantics. It handles both acyclic and recursive constraint patterns.
// Parameters:
//   - ep: SPARQL endpoint to query the data graph
//   - parsedDoc: the parsed and initialized SHACL document containing shapes and constraints
//   - ruleSet: the set of SHACL rules to apply during validation
//   - config: configuration options for the validation process
//
// Returns a ValidationReport indicating whether the data conforms to the shape constraints.
func answerShacl(ep *SparqlEndpoint, parsedDoc ShaclDocument, ruleSet *RuleSet, config config) *ValidationReport {

	debug := config.debug
	omitVR := config.omitVR
	vrOutFile := config.vrOutFile
	silent := config.silent
	forceLP := config.forceLP
	onlyLP := config.onlyLP
	onlyQueries := config.onlyQueries

	// if onlyLP || onlyQueries {
	// 	silent = true
	// }
	if !debug {
		log.SetOutput(io.Discard)
	} else {
		log.SetOutput(os.Stderr)
	}

	// for k, v := range parsedDoc.condAnswers {
	// 	fmt.Println("TABLE: ", k)
	// 	fmt.Println(v.Limit(5))
	// }

	if onlyQueries {
		fmt.Print("The produced SPAQRL queries:  \n\n")

		for _, query := range QueryStore {
			fmt.Println(abbr(query))
		}

		return nil

	}

	var c timeComposer
	start := time.Now()
	var d time.Duration
	var msec float64

	renameMap = make(map[string]string)
	reverseMap = make(map[string]string)

	parsedDoc.hasRules = (ruleSet != nil)

	// insertedConsequences tracks every triple derived by rules so far (fixpoint mode only).
	insertedConsequences := rdf.NewGraph("")

	if !config.stratified {
		// compile out ruleset if present
		if ruleSet != nil {
			if !silent && debug {
				fmt.Println("Compiling SHACL Rule Set into logic program ...")
			}

			consequences := getConsequences(ruleSet, ep, parsedDoc, debug, silent, []Table[rdf.Term]{})

			if consequences.Len() > 0 {
				if !silent && debug {
					fmt.Println("Inserting triples derived from rules into the endpoint: \n", consequences)
				}
				res := ep.Insert(consequences, parsedDoc.fromGraph, true)
				check(res)
				for t := range consequences.IterTriples() {
					insertedConsequences.AddTriple(t.Subject, t.Predicate, t.Object)
				}
			}
			d = time.Since(start)
			msec = d.Seconds() * float64(time.Second/time.Millisecond)
			c.times = append(c.times, labelTime{time: msec, label: "RuleSet compilation and execution"})
		}

		if !silent {
			fmt.Println("Checking conditional answers ... ")
		}

		start = time.Now()
		parsedDoc.AllCondAnswers(ep)
		d = time.Since(start)
		msec = d.Seconds() * float64(time.Second/time.Millisecond)
		c.times = append(c.times, labelTime{time: msec, label: "Conditional Table computation"})
		if !silent {
			fmt.Println("All conditinal answers found.")
		}
	}

	var res bool
	var invalidTargets map[string]Table[rdf.Term]
	var lp serialisedProgram
	var lpTables []Table[rdf.Term]

	if config.stratified {
		if err := parsedDoc.ValidateStrata(); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			return nil
		}
		if ruleSet != nil {
			if err := ruleSet.ValidateStrata(); err != nil {
				fmt.Fprintln(os.Stderr, "Error:", err)
				return nil
			}
		}

		maxStratum := parsedDoc.MaxStratum()
		if ruleSet != nil {
			if rsMax := ruleSet.MaxStratum(); rsMax > maxStratum {
				maxStratum = rsMax
			}
		}

		if !silent {
			fmt.Printf("Stratified evaluation: running %d strata.\n", maxStratum)
		}

		// AllCondAnswers must be computed before any LP generation.
		if !silent {
			fmt.Println("Checking conditional answers ... ")
		}
		startCond := time.Now()
		parsedDoc.AllCondAnswers(ep)
		c.times = append(c.times, labelTime{
			time:  time.Since(startCond).Seconds() * float64(time.Second/time.Millisecond),
			label: "Conditional Table computation",
		})

		for stratum := 1; stratum <= maxStratum; stratum++ {
			if !silent {
				fmt.Printf("Stratum %d ...\n", stratum)
			}

			startLP := time.Now()
			lp = parsedDoc.GetLPsForStratum(stratum)
			lpTables, _ = lp.Answer(debug, false)
			c.times = append(c.times, labelTime{
				time:  time.Since(startLP).Seconds() * float64(time.Second/time.Millisecond),
				label: fmt.Sprintf("Stratum %d LP solving", stratum),
			})

			startRules := time.Now()
			var filteredRS *RuleSet
			if ruleSet != nil {
				filteredRS = ruleSet.FilterByStratum(stratum)
			}
			consequences := getConsequences(filteredRS, ep, parsedDoc, debug, silent, lpTables)
			if consequences.Len() > 0 {
				if !silent && debug {
					fmt.Println("Inserting triples from stratum", stratum, "rules:\n", consequences)
				}
				res2 := ep.Insert(consequences, parsedDoc.fromGraph, true)
				check(res2)
				// Refresh condAnswers so the next stratum's LP sees the newly inserted triples.
				parsedDoc.answered = false
				parsedDoc.AllCondAnswers(ep)
			}
			c.times = append(c.times, labelTime{
				time:  time.Since(startRules).Seconds() * float64(time.Second/time.Millisecond),
				label: fmt.Sprintf("Stratum %d rule firing", stratum),
			})
		}

		// condAnswers is already current here: the stratum loop refreshes it
		// immediately after every insertion, and nothing modifies the graph
		// between the last refresh and this point.

		startFinal := time.Now()
		lp = parsedDoc.GetAllLPs()
		var undefinedTables []Table[rdf.Term]
		lpTables, undefinedTables = lp.Answer(debug, false)
		c.times = append(c.times, labelTime{
			time:  time.Since(startFinal).Seconds() * float64(time.Second/time.Millisecond),
			label: "Final LP solving",
		})

		err := parsedDoc.AdoptLPAnswers(lpTables)
		check(err)
		parsedDoc.AdoptLPUndefinedAnswers(undefinedTables)

		startVal := time.Now()
		res, invalidTargets = parsedDoc.ValidateLP(ep)
		c.times = append(c.times, labelTime{
			time:  time.Since(startVal).Seconds() * float64(time.Second/time.Millisecond),
			label: "Extracting answers from DLV",
		})

	} else if parsedDoc.IsRecursive() || forceLP || ruleSet != nil {
		if !silent {
			fmt.Println("Recursive document parsed, tranforming to LP and sending off to DLV.")
		}

		allAnswersComputed := false
		var lpUndefinedTables []Table[rdf.Term]

		for !allAnswersComputed {

			start := time.Now()
			lp = parsedDoc.GetAllLPs()
			d := time.Since(start)
			msec := d.Seconds() * float64(time.Second/time.Millisecond)
			c.times = append(c.times, labelTime{time: msec, label: "Logic Program generation"})

			if debug || onlyLP {
				fmt.Print("The produced Logic Program:  \n\n")
				fmt.Println(abbr(lp.String()))
				if onlyLP {
					return nil
				}
			}

			start = time.Now()
			// fmt.Println("Unified LP: ", lp)
			lpTables, lpUndefinedTables = lp.Answer(debug, false)
			d = time.Since(start)
			msec = d.Seconds() * float64(time.Second/time.Millisecond)
			c.times = append(c.times, labelTime{time: msec, label: "DLV solving"})

			// running the program again
			{
				if !silent && debug {
					fmt.Println("Compiling SHACL Rule Set into logic program ... again ...")
				}

				consequences := getConsequences(ruleSet, ep, parsedDoc, debug, silent, lpTables)

				// Fixpoint check: only continue if at least one derived triple is new.
				hasNew := false
				for t := range consequences.IterTriples() {
					if insertedConsequences.One(t.Subject, t.Predicate, t.Object) == nil {
						hasNew = true
						break
					}
				}

				if hasNew {
					if !silent && debug {
						fmt.Println("Inserting triples derived from rules into the endpoint: \n", consequences)
					}
					res := ep.Insert(consequences, parsedDoc.fromGraph, true)
					check(res)
					for t := range consequences.IterTriples() {
						insertedConsequences.AddTriple(t.Subject, t.Predicate, t.Object)
					}
					// Rule-derived triples may satisfy data-dependent constraints (e.g. sh:equals)
					// that were not yet true when AllCondAnswers last ran. Recompute so the next
					// LP generation reflects the updated graph.
					parsedDoc.answered = false
					parsedDoc.AllCondAnswers(ep)
				} else {
					allAnswersComputed = true // fixpoint reached: no new consequences
				}
			}

		}

		err := parsedDoc.AdoptLPAnswers(lpTables)
		check(err)
		parsedDoc.AdoptLPUndefinedAnswers(lpUndefinedTables)

		if debug {
			fmt.Println("Answer from DLV: ")
			for i := range lpTables {
				fmt.Println(lpTables[i].Limit(5))
			}
		}

		start = time.Now()
		res, invalidTargets = parsedDoc.ValidateLP(ep)
		d := time.Since(start)
		msec := d.Seconds() * float64(time.Second/time.Millisecond)
		c.times = append(c.times, labelTime{time: msec, label: "Extracing answers from DLV"})
	} else {
		start := time.Now()
		res, invalidTargets = parsedDoc.Validate(ep)
		d := time.Since(start)
		msec := d.Seconds() * float64(time.Second/time.Millisecond)
		c.times = append(c.times, labelTime{time: msec, label: "Unwinding acyclic cond. tables"})
	}

	if !silent {
		for _, v := range invalidTargets {
			if v.Len() > 0 {
				fmt.Println("Found a shape with invalid targets: \n", v.Limit(20))
			}
		}
	}

	green := color.New(color.FgGreen)
	red := color.New(color.FgRed)

	if !silent {
		fmt.Println("----------------------------------")
		fmt.Println("RESULT: --------------------------")

		if res {
			fmt.Println("Shacl Document valid: ", green.Sprint(res))
		} else {
			fmt.Println("Shacl Document valid: ", red.Sprint(res))
		}

		fmt.Println("----------------------------------")
	}
	// Producing a Validation Repot in case of failure

	// fmt.Println("ValidationResult in XML form: ")

	actual := &ValidationReport{conforms: res}
	var reports []ValidationResult

	allValid := true

	if !omitVR {
		start = time.Now()
		for _, v := range parsedDoc.shapeNames {
			// var reportsFromShape []ValidationResult

			switch t := v.(type) {
			case *NodeShape:
				if t.deactivated {
					continue
				}
				// fmt.Println("Computing VRs for shape ", t.GetIRI())
				valid, reportsOfShape := parsedDoc.GetValidationReport(t, ep)
				if !valid {
					allValid = false
				}
				if !valid && len(reportsOfShape) == 0 {
					log.Panic("Reporting not valid for NodeSHape ", t.IRI,
						" but no reports returned!")
				}

				reports = append(reports, reportsOfShape...)
			case *PropertyShape:
				if t.shape.deactivated {
					continue
				}
				// fmt.Println("Computing VRs for shape ", t.GetIRI())
				valid, repsOfShape := parsedDoc.GetVRProperty(t, ep, nil, "")
				if !valid {
					allValid = false
				}

				if !valid && len(repsOfShape) == 0 {
					log.Panic("Reporting not valid for PropertyShape ", t.name,
						" but no reports returned!")
				}

				reports = append(reports, repsOfShape...)
			}
		}
		// reports = removeDuplicateVR(reports)
		d = time.Since(start)
		msec = d.Seconds() * float64(time.Second/time.Millisecond)
		c.times = append(c.times, labelTime{time: msec, label: "Validation Report creation"})

		actual.results = reports
	}

	if !omitVR && allValid != res {

		if parsedDoc.IsRecursive() || forceLP {
			fmt.Println("\nGenerated LP: ", lp)

			fmt.Println("LP Tables: ")
			for i := range lpTables {
				fmt.Println(lpTables[i].Limit(10))
			}

			fmt.Println("log names of shapes")
			for name, shape := range parsedDoc.shapeNames {
				fmt.Println(shape.GetLogName())
				fmt.Println(parsedDoc.uncondAnswers[name])
				fmt.Println("Invalid Targets: ", invalidTargets[name])
			}
		}

		fmt.Println("Number of reports: ", len(reports))

		fmt.Println("VALIDATION REPORT: \n", actual)
		log.Panicln("Mismatch between ValidationResult & ValidationReports result! ", allValid, res)
	}

	if !silent && !omitVR && vrOutFile == nil {
		fmt.Println("VALIDATION REPORT: \n", abbr(actual.String()))
	} else if vrOutFile != nil {
		vrOutFile.WriteString(actual.String())
	}

	if config.timer {
		fmt.Println("\n\nTime Composition:")
		fmt.Println(c)
	}
	return actual
}

// used to collect the needed options for SHACL answer function, to avoid too many parameters
type config struct {
	debug       bool
	omitVR      bool
	vrOutFile   *os.File
	silent      bool
	forceLP     bool
	onlyLP      bool
	onlyQueries bool
	stratified  bool
	timer       bool
}

// binaryExists reports whether the binary at path is reachable — stat for paths
// containing a separator, LookPath for bare names.
func binaryExists(path string) bool {
	if strings.ContainsRune(path, '/') || strings.ContainsRune(path, os.PathSeparator) {
		_, err := os.Stat(path)
		return err == nil
	}
	_, err := exec.LookPath(path)
	return err == nil
}

// findDepScript searches for the appropriate dependency-download script next to
// the running executable, then in the current working directory.
// On Windows it looks for download_deps.ps1; on all other platforms download_deps.sh.
// Returns the script path and the interpreter command to run it with.
func findDepScript() (script, interpreter string, err error) {
	var name string
	if runtime.GOOS == "windows" {
		name = "download_deps.ps1"
		interpreter = "powershell"
	} else {
		name = "download_deps.sh"
		interpreter = "bash"
	}

	if exe, exeErr := os.Executable(); exeErr == nil {
		candidate := filepath.Join(filepath.Dir(exe), name)
		if _, statErr := os.Stat(candidate); statErr == nil {
			return candidate, interpreter, nil
		}
	}
	if _, statErr := os.Stat(name); statErr == nil {
		return name, interpreter, nil
	}
	return "", "", fmt.Errorf("%s not found next to executable or in working directory", name)
}

// ensureDependencies checks whether the required binaries are present and, if
// any are missing, locates and runs the platform-appropriate download script.
func ensureDependencies(needOxigraph bool) {
	dlvMissing := !binaryExists(dlv)
	oxiMissing := needOxigraph && func() bool {
		_, err := findOxigraph()
		return err != nil
	}()

	if !dlvMissing && !oxiMissing {
		return
	}

	script, interpreter, err := findDepScript()
	if err != nil {
		return // let execution continue; the real error will surface later
	}

	interpPath, err := exec.LookPath(interpreter)
	if err != nil {
		// Try the alternative PowerShell executable name on Windows
		if runtime.GOOS == "windows" {
			interpPath, err = exec.LookPath("pwsh")
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Dependencies missing. Run %s manually to set them up.\n", script)
			return
		}
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		// -ExecutionPolicy Bypass allows running unsigned local scripts
		cmd = exec.Command(interpPath, "-ExecutionPolicy", "Bypass", "-File", script)
	} else {
		cmd = exec.Command(interpPath, script)
	}

	fmt.Println("Missing dependencies detected — running", script)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: %s failed: %v\n", script, err)
	}
}

// cliOptions holds all command-line flags parsed by go-flags.
// Fields of type flags.Filename receive automatic shell completion for file paths.
type cliOptions struct {
	Endpoint          string         `short:"e" long:"endpoint"           description:"The URL to a SPARQL endpoint."`
	EndpointUpdate    string         `short:"E" long:"endpointUpdate"     description:"The URL to a SPARQL endpoint used for updating the data."`
	Local             bool           `short:"l" long:"local"              description:"Start a local in-memory Oxigraph SPARQL server. Requires --dataIncluded."`
	ShaclDoc          flags.Filename `short:"s" long:"shaclDoc"           description:"The file path to a SHACL document."`
	Dlv               flags.Filename `short:"d" long:"dlv"                description:"The location of the DLV binary used to evaluate recursive SHACL."`
	DataIncluded      bool           `short:"i" long:"dataIncluded"       description:"Set this to true if the SHACL document also contains the data to be checked."`
	ReuseData         bool           `            long:"reuseData"        description:"Use together with --dataIncluded and --endpoint when the target named graph was already populated separately (e.g. via a bulk import into GraphDB). Skips clearing the graph before inserting the SHACL doc's own triples and skips clearing it afterwards, so large pre-loaded datasets aren't re-parsed and re-inserted through this tool on every invocation."`
	User              string         `short:"u" long:"user"               description:"The username needed to access endpoint."`
	Password          string         `short:"p" long:"password"           description:"The password needed to access endpoint."`
	Debug             bool           `short:"D" long:"debug"              description:"Activating debugging features."`
	Silent            bool           `short:"S" long:"silent"             description:"Completely suppressing any stdio output."`
	PoseTestQuery     flags.Filename `short:"q" long:"poseTestQuery"      description:"A query to run and return the results. Used for testing/debug purposes."`
	OmitVR            bool           `short:"o" long:"omitVR"             description:"Omits outputting the Validation Report."`
	OutputVR          flags.Filename `short:"O" long:"outputVR"           description:"A filepath used to export the Validation Report in turtle notation."`
	ForceLP           bool           `short:"f" long:"forceLP"            description:"Force the translation into logic programs."`
	RuleSet           flags.Filename `short:"r" long:"ruleSet"            description:"The file path to a set of SHACL rules."`
	Stratified        bool           `short:"T" long:"stratified"         description:"Use stratified evaluation: each rule and shape must carry a [N]/sw:stratum annotation; strata are evaluated in order 1..N instead of iterating to fixpoint."`
	DemoOutputLP      bool           `short:"L" long:"demoOutputLP"       description:"Outputs only the produced LPs."`
	DemoOutputQueries bool           `short:"Q" long:"demoOutputQueries"  description:"Outputs only the produced SPARQL queries."`
	Timer             bool           `            long:"timer"             description:"Print time composition after validation."`
	Completion        string         `short:"c" long:"completion"         description:"Output a shell completion setup script and exit." choice:"bash" choice:"zsh" choice:"fish"`
}

// printCompletion outputs the one-liner shell setup that hooks shawell into the shell's
// completion system. go-flags handles the actual completion at runtime via COMP_LINE/COMP_POINT.
func printCompletion(shell string) {
	self, err := os.Executable()
	if err != nil {
		self = "shawellRules"
	}

	switch shell {
	case "bash":
		fmt.Printf(`_%[1]s_completion() {
    local args
    args=("${COMP_WORDS[@]:1}")
    COMPREPLY=( $(GO_FLAGS_COMPLETION=1 %[2]s "${args[@]}" 2>/dev/null) )
    return 0
}
complete -F _%[1]s_completion shawell
`, "shawell", self)
	case "zsh":
		fmt.Printf(`autoload -U +X bashcompinit && bashcompinit
_%[1]s_completion() {
    local args
    args=("${COMP_WORDS[@]:1}")
    COMPREPLY=( $(GO_FLAGS_COMPLETION=1 %[2]s "${args[@]}" 2>/dev/null) )
    return 0
}
complete -F _%[1]s_completion shawell
`, "shawell", self)
	case "fish":
		fmt.Printf(`function _shawell_complete
    set -lx GO_FLAGS_COMPLETION 1
    set args (commandline -opc)
    set -e args[1]
    %s $args 2>/dev/null
end
complete -c shawell -a '(_shawell_complete)' -f
`, self)
	}
}

// main is the entry point for the shawell tool.
// It parses command-line arguments, initializes the SPARQL endpoint and SHACL document,
// and orchestrates the validation process according to the specified configuration.
func main() {
	// ==============================================
	// Command-Line Argument Parsing

	exitCode := 0
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintln(os.Stderr, r)
			os.Exit(1)
		}
		os.Exit(exitCode)
	}()

	var opts cliOptions
	opts.Dlv = flags.Filename("bin/dlv")
	if runtime.GOOS == "windows" {
		opts.Dlv = flags.Filename("bin/dlv.exe")
	}

	parser := flags.NewParser(&opts, flags.Default)
	if _, err := parser.Parse(); err != nil {
		if e, ok := err.(*flags.Error); ok && e.Type == flags.ErrHelp {
			return
		}
		exitCode = 2
		return
	}

	if opts.Completion != "" {
		printCompletion(opts.Completion)
		return
	}

	// If only --shaclDoc is given with no endpoint or --local flag, assume --local --dataIncluded.
	if opts.ShaclDoc != "" && opts.Endpoint == "" && !opts.Local {
		opts.Local = true
		opts.DataIncluded = true
	}

	if (opts.Endpoint == "" && !opts.Local) || opts.ShaclDoc == "" {
		parser.WriteHelp(os.Stderr)
		exitCode = 2
		return
	}

	if opts.Local && !opts.DataIncluded {
		fmt.Fprintln(os.Stderr, "Error: --local requires --dataIncluded (the data must be in the SHACL document)")
		exitCode = 2
		return
	}

	usingUpdateEndpoint := opts.EndpointUpdate != ""

	// END Command-Line Argument Parsing
	// ==============================================

	// set DLV
	dlv = string(opts.Dlv)

	ensureDependencies(opts.Local)

	shaclDoc, err := os.Open(string(opts.ShaclDoc))
	check(err)
	defer shaclDoc.Close()

	var vrOutFile *os.File
	if opts.OutputVR != "" {
		vrOutFile, err = os.OpenFile(string(opts.OutputVR), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		check(err)
		defer vrOutFile.Close()
	}

	g2 := rdf.NewGraph(_sh)

	err = g2.Parse(shaclDoc, "text/turtle")
	check(err)

	// fmt.Println("Parsed Graph: ", g2)

	var endpoint *SparqlEndpoint
	if opts.Local {
		var oxiCleanup func()
		endpoint, oxiCleanup, err = StartOxigraph(opts.Debug)
		check(err)
		defer oxiCleanup()
	} else {
		endpoint = GetSparqlEndpoint(
			opts.Endpoint,
			opts.EndpointUpdate,
			opts.User,
			opts.Password,
			opts.Debug,
			usingUpdateEndpoint,
			"",
		)
	}

	// Test Query routine
	if opts.PoseTestQuery != "" {
		queryFile, err := os.ReadFile(string(opts.PoseTestQuery))
		check(err)

		endpoint.QueryString(string(queryFile))

		form := url.Values{}
		form.Set("query", string(queryFile))
		arg := form.Encode()

		fmt.Println("Argument: ", arg)

		exitCode = 0
		return
	}

	GetNameSpace(shaclDoc)

	var graphName string

	// check if data needs to be inserted into Endpoint
	if opts.DataIncluded {
		basename := filepath.Base(string(opts.ShaclDoc))
		fileName := strings.TrimSuffix(basename, filepath.Ext(basename))
		res := endpoint.Insert(g2, "<"+_sh+fileName+">", opts.ReuseData)
		check(res)
		graphName = "<" + _sh + fileName + ">"
	}

	parsedDoc := GetShaclDocument(g2, graphName, endpoint, opts.Debug)

	var ruleSet *RuleSet
	if opts.RuleSet != "" {

		if !opts.DataIncluded {
			log.Panicln("Support for SHACL rule sets currently only available for file inputs.")
		}

		rulesetFile, err := os.ReadFile(string(opts.RuleSet))
		check(err)

		ruleSetTemp, err := ParseRuleSet(string(rulesetFile))
		check(err)
		ruleSet = &ruleSetTemp
	}

	if opts.ForceLP || opts.DemoOutputLP {
		demoLP = true
	}

	parsedDoc.debug = opts.Debug
	var addedText string
	if !opts.Debug {
		it := color.New(color.Italic)
		addedText = it.Sprint("(use --debug to also show blank Shapes)")
	}
	if !opts.Silent {
		fmt.Println("The parsed SHACL Document:", addedText, parsedDoc.String())

		if opts.RuleSet != "" {
			fmt.Print("The parsed SHACL Rule Set:\n", ruleSet.StringGeneral(false), "\n")
		}
	}

	// set active
	activeDoc = &parsedDoc

	// set up needed config for answerShacl
	config := config{
		debug:       opts.Debug,
		omitVR:      opts.OmitVR,
		vrOutFile:   vrOutFile,
		silent:      opts.Silent,
		forceLP:     opts.ForceLP,
		onlyLP:      opts.DemoOutputLP,
		onlyQueries: opts.DemoOutputQueries,
		stratified:  opts.Stratified,
		timer:       opts.Timer,
	}

	// Main Routine
	vr := answerShacl(endpoint, parsedDoc, ruleSet, config)

	if !vr.conforms {
		exitCode = 1
	}

	// If needed, clean up the named graph afterwards
	if opts.DataIncluded && !opts.ReuseData {
		endpoint.ClearGraph(parsedDoc.fromGraph)
	}

}
