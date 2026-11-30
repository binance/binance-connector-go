/*
Portfolio Margin REST API

Access account information, manage margin positions, and trade with Binance Portfolio Margin.
*/

package models

import (
	"encoding/json"

	"github.com/binance/binance-connector-go/common/v2/common"
)

// checks if the CancelAllCmAlgoOpenOrdersResponse type satisfies the MappedNullable interface at compile time
var _ common.MappedNullable = &CancelAllCmAlgoOpenOrdersResponse{}

// CancelAllCmAlgoOpenOrdersResponse struct for CancelAllCmAlgoOpenOrdersResponse
type CancelAllCmAlgoOpenOrdersResponse struct {
	Code                 *int32  `json:"code,omitempty"`
	Msg                  *string `json:"msg,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _CancelAllCmAlgoOpenOrdersResponse CancelAllCmAlgoOpenOrdersResponse

// NewCancelAllCmAlgoOpenOrdersResponse instantiates a new CancelAllCmAlgoOpenOrdersResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCancelAllCmAlgoOpenOrdersResponse() *CancelAllCmAlgoOpenOrdersResponse {
	this := CancelAllCmAlgoOpenOrdersResponse{}
	return &this
}

// NewCancelAllCmAlgoOpenOrdersResponseWithDefaults instantiates a new CancelAllCmAlgoOpenOrdersResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCancelAllCmAlgoOpenOrdersResponseWithDefaults() *CancelAllCmAlgoOpenOrdersResponse {
	this := CancelAllCmAlgoOpenOrdersResponse{}
	return &this
}

// GetCode returns the Code field value if set, zero value otherwise.
func (o *CancelAllCmAlgoOpenOrdersResponse) GetCode() int32 {
	if o == nil || common.IsNil(o.Code) {
		var ret int32
		return ret
	}
	return *o.Code
}

// GetCodeOk returns a tuple with the Code field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CancelAllCmAlgoOpenOrdersResponse) GetCodeOk() (*int32, bool) {
	if o == nil || common.IsNil(o.Code) {
		return nil, false
	}
	return o.Code, true
}

// HasCode returns a boolean if a field has been set.
func (o *CancelAllCmAlgoOpenOrdersResponse) HasCode() bool {
	if o != nil && !common.IsNil(o.Code) {
		return true
	}

	return false
}

// SetCode gets a reference to the given int32 and assigns it to the Code field.
func (o *CancelAllCmAlgoOpenOrdersResponse) SetCode(v int32) {
	o.Code = &v
}

// GetMsg returns the Msg field value if set, zero value otherwise.
func (o *CancelAllCmAlgoOpenOrdersResponse) GetMsg() string {
	if o == nil || common.IsNil(o.Msg) {
		var ret string
		return ret
	}
	return *o.Msg
}

// GetMsgOk returns a tuple with the Msg field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CancelAllCmAlgoOpenOrdersResponse) GetMsgOk() (*string, bool) {
	if o == nil || common.IsNil(o.Msg) {
		return nil, false
	}
	return o.Msg, true
}

// HasMsg returns a boolean if a field has been set.
func (o *CancelAllCmAlgoOpenOrdersResponse) HasMsg() bool {
	if o != nil && !common.IsNil(o.Msg) {
		return true
	}

	return false
}

// SetMsg gets a reference to the given string and assigns it to the Msg field.
func (o *CancelAllCmAlgoOpenOrdersResponse) SetMsg(v string) {
	o.Msg = &v
}

func (o CancelAllCmAlgoOpenOrdersResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CancelAllCmAlgoOpenOrdersResponse) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !common.IsNil(o.Code) {
		toSerialize["code"] = o.Code
	}
	if !common.IsNil(o.Msg) {
		toSerialize["msg"] = o.Msg
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *CancelAllCmAlgoOpenOrdersResponse) UnmarshalJSON(data []byte) (err error) {
	varCancelAllCmAlgoOpenOrdersResponse := _CancelAllCmAlgoOpenOrdersResponse{}

	err = json.Unmarshal(data, &varCancelAllCmAlgoOpenOrdersResponse)

	if err != nil {
		return err
	}

	*o = CancelAllCmAlgoOpenOrdersResponse(varCancelAllCmAlgoOpenOrdersResponse)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "code")
		delete(additionalProperties, "msg")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableCancelAllCmAlgoOpenOrdersResponse struct {
	value *CancelAllCmAlgoOpenOrdersResponse
	isSet bool
}

func (v NullableCancelAllCmAlgoOpenOrdersResponse) Get() *CancelAllCmAlgoOpenOrdersResponse {
	return v.value
}

func (v *NullableCancelAllCmAlgoOpenOrdersResponse) Set(val *CancelAllCmAlgoOpenOrdersResponse) {
	v.value = val
	v.isSet = true
}

func (v NullableCancelAllCmAlgoOpenOrdersResponse) IsSet() bool {
	return v.isSet
}

func (v *NullableCancelAllCmAlgoOpenOrdersResponse) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCancelAllCmAlgoOpenOrdersResponse(val *CancelAllCmAlgoOpenOrdersResponse) *NullableCancelAllCmAlgoOpenOrdersResponse {
	return &NullableCancelAllCmAlgoOpenOrdersResponse{value: val, isSet: true}
}

func (v NullableCancelAllCmAlgoOpenOrdersResponse) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCancelAllCmAlgoOpenOrdersResponse) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
