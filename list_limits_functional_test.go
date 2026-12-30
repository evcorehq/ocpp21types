//go:build !unit && !integration

package ocpp21types

import (
	"go/ast"
	"strconv"
	"strings"
	"testing"
)

// maxItemsFunc is the function that checks the number of items of a list. Its
// first argument is the field and its last argument is the limit.
const maxItemsFunc = "maxItems"

// TestLists_LimitsMatchTheGodoc checks the limit of each list in the code
// against the cardinality in the godoc of its field. TestSchemas_Classes
// checks that cardinality against the schemas. The tests of the classes use the
// constants of the package, so they do not see a wrong limit.
func TestLists_LimitsMatchTheGodoc(t *testing.T) {
	t.Parallel()

	files := parsePackageFiles(t)
	constants := constantValues(files)

	for _, file := range files {
		checked := checkedLimits(file, constants)
		for field, limit := range documentedLimits(file) {
			if checked[field] != limit {
				t.Errorf("the code allows %q items of %s, "+
					"and its godoc says %s", checked[field], field, limit)
			}
		}
	}
}

// constantValues returns the source text of the value of each constant of the
// package that is a literal, without quotes.
func constantValues(files []*ast.File) map[string]string {
	values := map[string]string{}

	for _, spec := range constSpecs(files) {
		for index, name := range spec.Names {
			if index < len(spec.Values) {
				values[name.Name] = literalText(spec.Values[index], nil)
			}
		}
	}

	return values
}

// literalText returns the text of a literal, or of a constant that is one.
func literalText(expr ast.Expr, constants map[string]string) string {
	switch value := expr.(type) {
	case *ast.BasicLit:
		return strings.Trim(value.Value, `"`)
	case *ast.Ident:
		return constants[value.Name]
	default:
		return ""
	}
}

// documentedLimits returns the maximum number of items of each list of the
// class in file, by the spec name of the field, as its godoc states it.
func documentedLimits(file *ast.File) map[string]string {
	limits := map[string]string{}

	for _, decl := range file.Decls {
		for _, fields := range sourceClasses(declTypeSpecs(decl)) {
			for _, field := range fields {
				addLimit(limits, field)
			}
		}
	}

	return limits
}

// addLimit adds the limit of field when it is a list that has one.
func addLimit(limits map[string]string, field goField) {
	doc := parseFieldDoc(field.doc)
	if doc == nil || !strings.HasPrefix(field.goType, listPrefix) {
		return
	}

	_, upper, _ := strings.Cut(doc.cardinality, cardinalitySeparator)

	_, err := strconv.Atoi(upper)
	if err == nil {
		limits[doc.jsonName] = upper
	}
}

// checkedLimits returns the limit of each call of maxItems in file, by field.
func checkedLimits(
	file *ast.File, constants map[string]string,
) map[string]string {
	limits := map[string]string{}

	for node := range ast.Preorder(file) {
		call, isCall := node.(*ast.CallExpr)
		if !isCall {
			continue
		}

		name, isName := call.Fun.(*ast.Ident)
		if isName && name.Name == maxItemsFunc {
			field := literalText(call.Args[astFirst], constants)
			last := call.Args[len(call.Args)-astOne]
			limits[field] = literalText(last, constants)
		}
	}

	return limits
}
