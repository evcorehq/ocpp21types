//go:build !functional && !integration

package ocpp21types

import (
	"strings"
	"testing"
)

const (
	// testHidden is the text in place of a secret.
	testHidden = "[hidden]"
	// testValue is the value of a variable.
	testValue = "1234"
	// testSecretVariable is the name of a variable that holds a secret.
	testSecretVariable = "BasicAuthPassword"
)

// testVariableNamed returns the VariableType with the name.
func testVariableNamed(t *testing.T, name string) VariableType {
	t.Helper()

	return NewVariableType(VariableTypeFields{
		Name:       must[IdentifierString50](t)(NewIdentifierString50(name)),
		Instance:   nil,
		CustomData: nil,
	})
}

// String hides the value of each variable that holds a secret, in any case.
func TestClassText_addVariableValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want string
	}{
		{testSecretVariable, testHidden},
		{"basicauthpassword", testHidden},
		{"ApnPassword", testHidden},
		{"SimPin", testHidden},
		{"VpnKey", testHidden},
		{"SharedSecret", testHidden},
		{"Power", testValue},
		{"PublicKey", testValue},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			text := newClassText("Class")
			text.addVariableValue(
				attributeValueField, testVariableNamed(t, test.name), testValue,
			)
			wantString(
				t, text.String(), "Class{attributeValue: "+test.want+"}",
			)
		})
	}
}

// String hides the user name and the password of a URL (N01.FR.17).
func TestClassText_addURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		url  string
		want string
	}{
		{
			"user and password", "https://cs1:s3cret@csms.org/logs",
			"https://[hidden]@csms.org/logs",
		},
		{
			"slash in the password", "ftp://cs1:s3/cret@csms.org/logs",
			"ftp://[hidden]@csms.org/logs",
		},
		{"none", "https://csms.org/logs", "https://csms.org/logs"},
		{
			"user only", "https://cs1@csms.org/logs",
			"https://[hidden]@csms.org/logs",
		},
		{
			"at sign in the path", "https://csms.org/logs/a@b",
			"https://csms.org/logs/a@b",
		},
		{
			"at sign in the query", "https://csms.org/logs?to=a@b",
			"https://csms.org/logs?to=a@b",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			text := newClassText("Class")
			text.addURL("location", test.url)
			wantString(t, text.String(), "Class{location: "+test.want+"}")
		})
	}
}

// The classes with a secret in a value or in a URL do not show it.
func TestString_hidesSecrets(t *testing.T) {
	t.Parallel()

	const (
		secret = "s3cret-Passw0rd-1234"
		url    = "https://cs1:" + secret + "@csms.org/x"
	)

	variable := testVariableNamed(t, "BasicAuthPassword")
	location := must[String2000](t)(NewString2000(url))
	value := must[String2500](t)(NewString2500(secret))

	var setFields SetVariableDataTypeFields

	setFields.AttributeValue = must[String2500](t)(NewString2500(secret))
	setFields.Component = testComponent(t)
	setFields.Variable = variable

	var resultFields GetVariableResultTypeFields

	resultFields.AttributeStatus = GetVariableStatusEnumTypeAccepted
	resultFields.AttributeValue = &value
	resultFields.Component = testComponent(t)
	resultFields.Variable = variable

	var logFields LogParametersTypeFields

	logFields.RemoteLocation = location

	var firmwareFields FirmwareTypeFields

	firmwareFields.Location = location

	set := must[SetVariableDataType](t)(NewSetVariableDataType(setFields))
	result := must[GetVariableResultType](t)(
		NewGetVariableResultType(resultFields),
	)
	logs := NewLogParametersType(logFields)
	firmware := NewFirmwareType(firmwareFields)

	for _, text := range []string{
		set.String(), result.String(), logs.String(), firmware.String(),
	} {
		if strings.Contains(text, secret) {
			t.Errorf("String shows the secret: %s", text)
		}
	}
}

// String hides the value of a password also in an event.
func TestEventDataType_String_secret(t *testing.T) {
	t.Parallel()

	timestamp := must[DateTime](t)(NewDateTime(testTimestamp))
	value := must[String2500](t)(NewString2500(testValue))

	for name, want := range map[string]string{
		testSecretVariable: testHidden, "Power": testValue,
	} {
		event := must[EventDataType](t)(NewEventDataType(EventDataTypeFields{
			EventId:               mustInteger(t, oneItem),
			Timestamp:             timestamp,
			Trigger:               EventTriggerEnumTypeDelta,
			Cause:                 nil,
			ActualValue:           value,
			TechCode:              nil,
			TechInfo:              nil,
			Cleared:               nil,
			TransactionId:         nil,
			VariableMonitoringId:  nil,
			Severity:              nil,
			EventNotificationType: EventNotificationEnumTypeCustomMonitor,
			Component:             testComponent(t),
			Variable:              testVariableNamed(t, name),
			CustomData:            nil,
		}))

		if !strings.Contains(event.String(), "actualValue: "+want+",") {
			t.Errorf("%s: got %s, want actualValue %s", name, event, want)
		}
	}
}
