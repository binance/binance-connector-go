/*
Portfolio Margin REST API

Access account information, manage margin positions, and trade with Binance Portfolio Margin.
*/

package models

import (
	"encoding/json"

	"github.com/binance/binance-connector-go/common/v2/common"
)

// checks if the CancelCmAlgoOrderResponse type satisfies the MappedNullable interface at compile time
var _ common.MappedNullable = &CancelCmAlgoOrderResponse{}

// CancelCmAlgoOrderResponse struct for CancelCmAlgoOrderResponse
type CancelCmAlgoOrderResponse struct {
	Complete             *bool `json:"complete,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _CancelCmAlgoOrderResponse CancelCmAlgoOrderResponse

// NewCancelCmAlgoOrderResponse instantiates a new CancelCmAlgoOrderResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCancelCmAlgoOrderResponse() *CancelCmAlgoOrderResponse {
	this := CancelCmAlgoOrderResponse{}
	return &this
}

// NewCancelCmAlgoOrderResponseWithDefaults instantiates a new CancelCmAlgoOrderResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCancelCmAlgoOrderResponseWithDefaults() *CancelCmAlgoOrderResponse {
	this := CancelCmAlgoOrderResponse{}
	return &this
}

// GetComplete returns the Complete field value if set, zero value otherwise.
func (o *CancelCmAlgoOrderResponse) GetComplete() bool {
	if o == nil || common.IsNil(o.Complete) {
		var ret bool
		return ret
	}
	return *o.Complete
}

// GetCompleteOk returns a tuple with the Complete field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CancelCmAlgoOrderResponse) GetCompleteOk() (*bool, bool) {
	if o == nil || common.IsNil(o.Complete) {
		return nil, false
	}
	return o.Complete, true
}

// HasComplete returns a boolean if a field has been set.
func (o *CancelCmAlgoOrderResponse) HasComplete() bool {
	if o != nil && !common.IsNil(o.Complete) {
		return true
	}

	return false
}

// SetComplete gets a reference to the given bool and assigns it to the Complete field.
func (o *CancelCmAlgoOrderResponse) SetComplete(v bool) {
	o.Complete = &v
}

func (o CancelCmAlgoOrderResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CancelCmAlgoOrderResponse) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !common.IsNil(o.Complete) {
		toSerialize["complete"] = o.Complete
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *CancelCmAlgoOrderResponse) UnmarshalJSON(data []byte) (err error) {
	varCancelCmAlgoOrderResponse := _CancelCmAlgoOrderResponse{}

	err = json.Unmarshal(data, &varCancelCmAlgoOrderResponse)

	if err != nil {
		return err
	}

	*o = CancelCmAlgoOrderResponse(varCancelCmAlgoOrderResponse)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "complete")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableCancelCmAlgoOrderResponse struct {
	value *CancelCmAlgoOrderResponse
	isSet bool
}

func (v NullableCancelCmAlgoOrderResponse) Get() *CancelCmAlgoOrderResponse {
	return v.value
}

func (v *NullableCancelCmAlgoOrderResponse) Set(val *CancelCmAlgoOrderResponse) {
	v.value = val
	v.isSet = true
}

func (v NullableCancelCmAlgoOrderResponse) IsSet() bool {
	return v.isSet
}

func (v *NullableCancelCmAlgoOrderResponse) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCancelCmAlgoOrderResponse(val *CancelCmAlgoOrderResponse) *NullableCancelCmAlgoOrderResponse {
	return &NullableCancelCmAlgoOrderResponse{value: val, isSet: true}
}

func (v NullableCancelCmAlgoOrderResponse) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCancelCmAlgoOrderResponse) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
