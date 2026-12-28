//go:build !functional && !integration

package ocpp21types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// Example shows the pattern that every type follows: build each field with its
// own constructor, then the class, and read a failure as a *ValidationError
// that cites the section of the spec, when the spec has the rule.
func Example() {
	// Values that arrive from the other party, as text.
	status, err := types.ParseAuthorizationStatusEnumType("Accepted")
	if err != nil {
		fmt.Println(err)

		return
	}

	expiry, err := types.NewDateTime("2026-12-31T23:59:59+01:00")
	if err != nil {
		fmt.Println(err)

		return
	}

	info, err := types.NewIdTokenInfoType(types.IdTokenInfoTypeFields{
		Status:              status,
		CacheExpiryDateTime: &expiry,
		ChargingPriority:    nil,
		Language1:           nil,
		EvseId:              nil,
		Language2:           nil,
		GroupIdToken:        nil,
		PersonalMessage:     nil,
		CustomData:          nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(info)

	// A value that breaks a rule returns a *ValidationError.
	_, err = types.ParseAuthorizationStatusEnumType("accepted")

	validationErr, isValidationErr := errors.AsType[*types.ValidationError](err)
	if isValidationErr {
		fmt.Println(validationErr.Type, validationErr.Section)
		fmt.Println(errors.Is(err, types.ErrInvalidValue))
	}
	// Output:
	// IdTokenInfoType{status: Accepted, cacheExpiryDateTime: 2026-12-31T22:59:59Z}
	// AuthorizationStatusEnumType Enumerations 3.3
	// true
}
