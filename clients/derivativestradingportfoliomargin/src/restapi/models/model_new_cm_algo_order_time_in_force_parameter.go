/*
Portfolio Margin REST API

Access account information, manage margin positions, and trade with Binance Portfolio Margin.
*/

package models

import (
	"encoding/json"
	"fmt"
)

// NewCmAlgoOrderTimeInForceParameter the model 'NewCmAlgoOrderTimeInForceParameter'
type NewCmAlgoOrderTimeInForceParameter string

// List of newCmAlgoOrder_timeInForce_parameter
const (
	NewCmAlgoOrderTimeInForceParameterIoc NewCmAlgoOrderTimeInForceParameter = "IOC"
	NewCmAlgoOrderTimeInForceParameterGtc NewCmAlgoOrderTimeInForceParameter = "GTC"
	NewCmAlgoOrderTimeInForceParameterFok NewCmAlgoOrderTimeInForceParameter = "FOK"
	NewCmAlgoOrderTimeInForceParameterGtx NewCmAlgoOrderTimeInForceParameter = "GTX"
)

// All allowed values of NewCmAlgoOrderTimeInForceParameter enum
var AllowedNewCmAlgoOrderTimeInForceParameterEnumValues = []NewCmAlgoOrderTimeInForceParameter{
	"IOC",
	"GTC",
	"FOK",
	"GTX",
}

func (v *NewCmAlgoOrderTimeInForceParameter) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := NewCmAlgoOrderTimeInForceParameter(value)
	for _, existing := range AllowedNewCmAlgoOrderTimeInForceParameterEnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid NewCmAlgoOrderTimeInForceParameter", value)
}

// NewNewCmAlgoOrderTimeInForceParameterFromValue returns a pointer to a valid NewCmAlgoOrderTimeInForceParameter
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewNewCmAlgoOrderTimeInForceParameterFromValue(v string) (*NewCmAlgoOrderTimeInForceParameter, error) {
	ev := NewCmAlgoOrderTimeInForceParameter(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for NewCmAlgoOrderTimeInForceParameter: valid values are %v", v, AllowedNewCmAlgoOrderTimeInForceParameterEnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v NewCmAlgoOrderTimeInForceParameter) IsValid() bool {
	for _, existing := range AllowedNewCmAlgoOrderTimeInForceParameterEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to newCmAlgoOrder_timeInForce_parameter value
func (v NewCmAlgoOrderTimeInForceParameter) Ptr() *NewCmAlgoOrderTimeInForceParameter {
	return &v
}

type NullableNewCmAlgoOrderTimeInForceParameter struct {
	value *NewCmAlgoOrderTimeInForceParameter
	isSet bool
}

func (v NullableNewCmAlgoOrderTimeInForceParameter) Get() *NewCmAlgoOrderTimeInForceParameter {
	return v.value
}

func (v *NullableNewCmAlgoOrderTimeInForceParameter) Set(val *NewCmAlgoOrderTimeInForceParameter) {
	v.value = val
	v.isSet = true
}

func (v NullableNewCmAlgoOrderTimeInForceParameter) IsSet() bool {
	return v.isSet
}

func (v *NullableNewCmAlgoOrderTimeInForceParameter) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableNewCmAlgoOrderTimeInForceParameter(val *NewCmAlgoOrderTimeInForceParameter) *NullableNewCmAlgoOrderTimeInForceParameter {
	return &NullableNewCmAlgoOrderTimeInForceParameter{value: val, isSet: true}
}

func (v NullableNewCmAlgoOrderTimeInForceParameter) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableNewCmAlgoOrderTimeInForceParameter) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
