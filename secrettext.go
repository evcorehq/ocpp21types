package ocpp21types

import (
	"regexp"
	"strings"
)

// secretVariables are the parts of a variable name that tell of a password, a
// PIN or a key: BasicAuthPassword, ApnPassword, VpnPassword, SimPin, VpnKey and
// SharedSecret. They are in lower case, because an identifierString is
// case-insensitive.
//
//nolint:gochecknoglobals // A constant list.
var secretVariables = []string{"password", "simpin", "vpnkey", "secret"}

// userInfo is the user name and the password of a URL (N01.FR.17). A password
// can hold a slash that is not escaped, so with a colon before the first slash
// it ends at the last at sign of the path. Without one, an at sign in the path
// stays.
var userInfo = regexp.MustCompile(
	`://(?:[^\s/?#]*:[^\s?#]*|[^\s/?#]*)@`,
)

// addVariableValue writes attributeValue. It hides the value of a variable that
// holds a secret.
func (c *classText) addVariableValue(variable VariableType, value string) {
	name := strings.ToLower(variable.Name().String())

	for _, part := range secretVariables {
		if strings.Contains(name, part) {
			c.secret("attributeValue")

			return
		}
	}

	c.add("attributeValue", value)
}

// addURL writes a field that holds a URL. It hides the user name and the
// password.
func (c *classText) addURL(field, value string) {
	c.add(field, userInfo.ReplaceAllLiteralString(value, "://[hidden]@"))
}
