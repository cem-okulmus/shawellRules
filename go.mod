module github.com/cem-okulmus/shawellRules

go 1.25.0

require (
	github.com/cem-okulmus/rdf2go-1 v0.1.6
	github.com/fatih/color v1.19.0
	github.com/knakk/rdf v0.0.0-20260317081859-15b52521cde6
)

require (
	github.com/cem-okulmus/gon3-1 v0.2.3 // indirect
	github.com/jessevdk/go-flags v1.6.1
	github.com/knakk/digest v0.0.0-20160404164910-fd45becddc49 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.22 // indirect
	golang.org/x/sys v0.45.0 // indirect
)

require (
	github.com/alecthomas/participle v0.7.1
	github.com/knakk/sparql v0.0.0-20240119140508-255b851aa040
	github.com/linkeddata/gojsonld v0.0.0-20170418210642-4f5db6791326 // indirect
	github.com/rychipman/easylex v0.0.0-20160129204217-49ee7767142f // indirect
)

replace (
	github.com/cem-okulmus/MyRDF2Go v0.1.3 => ../rdf2go-1
	github.com/cem-okulmus/gon3-1 v0.2.2 => ../gon3-1
)
