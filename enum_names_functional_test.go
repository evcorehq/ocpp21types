//go:build !unit && !integration

package ocpp21types

import (
	"go/ast"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// TestParseEnum_ConstantNamesMatchValues checks that the name of every
// enumeration constant is its type name followed by its value, in any case and
// without the characters that are not a letter or a digit, for example
// ConnectorStatusEnumTypeFaulted = "Faulted". The Parse tests use the
// spec values as literals, so only this test catches two swapped values.
func TestParseEnum_ConstantNamesMatchValues(t *testing.T) {
	t.Parallel()

	for _, valueSpec := range constSpecs(parsePackageFiles(t)) {
		if isEnumerationValue(valueSpec) {
			checkConstantName(t, valueSpec)
		}
	}
}

// checkConstantName fails the test unless each name of valueSpec is its
// type name followed by constantSuffix of its value.
func checkConstantName(t *testing.T, valueSpec *ast.ValueSpec) {
	t.Helper()

	typeName, ok := valueSpec.Type.(*ast.Ident)
	if !ok {
		t.Fatalf("%s: type is not a plain name", valueSpec.Names[astFirst])
	}

	value := stringLiteral(valueSpec.Values[astFirst])
	want := typeName.Name + constantSuffix(value)

	for _, name := range valueSpec.Names {
		if !strings.EqualFold(name.Name, want) {
			t.Errorf("%s = %q, want the name %s", name.Name, value, want)
		}
	}
}

// constantSuffix returns value with the first letter of each word in upper
// case and every character that is not a letter or a digit left out.
func constantSuffix(value string) string {
	var suffix strings.Builder

	wordStart := true

	for _, char := range value {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			wordStart = true

			continue
		}

		if wordStart {
			char = unicode.ToUpper(char)
			wordStart = false
		}

		_, _ = suffix.WriteRune(char)
	}

	return suffix.String()
}

// stringLiteral returns the value of a string literal, optionally in
// parentheses. It returns "" for another expression.
func stringLiteral(expr ast.Expr) string {
	if paren, ok := expr.(*ast.ParenExpr); ok {
		expr = paren.X
	}

	lit, ok := expr.(*ast.BasicLit)
	if !ok {
		return ""
	}

	value, _ := strconv.Unquote(lit.Value)

	return value
}
