package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: generate_ast <output directory>")
		os.Exit(64)
	}
	outputDir := os.Args[1]

	defineAst(outputDir, "Expr", []string{
		"Binary   : left Expr, operator Token, right Expr",
		"Grouping : expression Expr",
		"Literal  : value any",
		"Unary    : operator Token, right Expr",
	})
}

func defineAst(outputDir, baseName string, types []string) {
	path := outputDir + "/" + strings.ToLower(baseName) + ".go"
	f, err := os.Create(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()

	fmt.Fprintln(f, "package main")
	fmt.Fprintln(f)

	defineVisitor(f, baseName, types)

	fmt.Fprintf(f, "type %s interface {\n", baseName)
	fmt.Fprintf(f, "\t%sNode()\n", strings.ToLower(baseName))
	fmt.Fprintf(f, "\tAccept(%sVisitor) any\n", baseName)
	fmt.Fprintln(f, "}")

	for _, t := range types {
		parts := strings.SplitN(t, ":", 2)
		className := strings.TrimSpace(parts[0])
		fields := strings.TrimSpace(parts[1])
		defineType(f, baseName, className, fields)
	}
}

func defineVisitor(f *os.File, baseName string, types []string) {
	fmt.Fprintf(f, "type %sVisitor interface {\n", baseName)
	for _, t := range types {
		typeName := strings.TrimSpace(strings.SplitN(t, ":", 2)[0])
		fmt.Fprintf(f, "\tVisit%s%s(*%s) any\n", typeName, baseName, typeName)
	}
	fmt.Fprintln(f, "}")
	fmt.Fprintln(f)
}

func defineType(f *os.File, baseName, className, fieldList string) {
	fmt.Fprintln(f)
	fmt.Fprintf(f, "type %s struct {\n", className)

	fields := strings.Split(fieldList, ", ")
	for _, field := range fields {
		fmt.Fprintf(f, "\t%s\n", field)
	}
	fmt.Fprintln(f, "}")
	fmt.Fprintln(f)
	fmt.Fprintf(f, "func (e *%s) %sNode() {}\n", className, strings.ToLower(baseName))
	fmt.Fprintln(f)
	fmt.Fprintf(f, "func (e *%s) Accept(v %sVisitor) any {\n", className, baseName)
	fmt.Fprintf(f, "\treturn v.Visit%s%s(e)\n", className, baseName)
	fmt.Fprintln(f, "}")
}
