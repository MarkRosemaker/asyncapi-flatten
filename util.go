package flatten

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ettle/strcase"
)

// uniqueName is name, made a valid component name, or else that with the
// lowest number after it that m has no entry for.
func uniqueName[M ~map[string]V, V any](m M, name string) string {
	name = componentName(name)
	idx := 1
	altName := name

	for {
		if _, ok := m[altName]; !ok {
			return altName
		}

		idx++
		altName = fmt.Sprintf("%s%d", name, idx)
	}
}

var (
	notInComponentName = regexp.MustCompile(`[^a-zA-Z0-9.\-_]+`)
	notInGoName        = regexp.MustCompile(`[^a-zA-Z0-9]+`)
)

// componentName is name with a dash for whatever a component name may not
// hold, as the slash of a message named user/created, or "Unnamed" where
// nothing is left.
func componentName(name string) string {
	if name != "" && !notInComponentName.MatchString(name) {
		return name
	}

	if name = strings.Trim(notInComponentName.ReplaceAllString(name, "-"), "-"); name == "" {
		return "Unnamed"
	}

	return name
}

// goName is name in Go's PascalCase. Anything but an ASCII letter or digit
// separates words, as the @ of a property named @type does.
func goName(name string) string {
	return strcase.ToGoPascal(notInGoName.ReplaceAllString(name, " "))
}
