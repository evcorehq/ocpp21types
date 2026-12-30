//go:build !unit && !integration

package ocpp21types

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	// sharedField finds a pointer or a list in the Fields of a class, such as
	// "CustomData *CustomDataType".
	sharedField = regexp.MustCompile(`(?m)^\t([A-Z]\w*)\s+(?:\*|\[\])`)
	// storedField finds a field that a constructor stores as it is, such as
	// "customData: fields.CustomData,".
	storedField = regexp.MustCompile(`(?m)^\t+\w+:\s+fields\.(\w+),$`)
	// returnedField finds an accessor that returns a pointer or a list of the
	// class itself.
	returnedField = regexp.MustCompile(
		`func \(\w+ \w+\) (\w+)\(\) (?:\*|\[\])[^\n]*\{\n` +
			`(?:\t[^\n]*\n|\n)*?\t+return \w+\.\w+\n`,
	)
)

// TestClasses_CopyPointersAndLists checks in the source that no class shares
// memory with its caller: a constructor and an accessor copy each pointer and
// each list. A lost copy changes no other test.
func TestClasses_CopyPointersAndLists(t *testing.T) {
	t.Parallel()

	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}

	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}

		source, readErr := os.ReadFile(path) //nolint:gosec // our own source
		if readErr != nil {
			t.Fatal(readErr)
		}

		checkCopies(t, path, string(source))
	}
}

// checkCopies fails the test for each field in source that is not copied.
func checkCopies(t *testing.T, path, source string) {
	t.Helper()

	shared := firstGroups(sharedField, source)

	for _, name := range firstGroups(storedField, source) {
		if slices.Contains(shared, name) {
			t.Errorf("%s: the constructor does not copy %s", path, name)
		}
	}

	for _, name := range firstGroups(returnedField, source) {
		t.Errorf("%s: %s does not return a copy", path, name)
	}
}

// firstGroups returns the first group of each match of pattern in source.
func firstGroups(pattern *regexp.Regexp, source string) []string {
	const (
		all        = -1
		firstGroup = 1
	)

	matches := pattern.FindAllStringSubmatch(source, all)
	groups := make([]string, len(matches))

	for i, match := range matches {
		groups[i] = match[firstGroup]
	}

	return groups
}
