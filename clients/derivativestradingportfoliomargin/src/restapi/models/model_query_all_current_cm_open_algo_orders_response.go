/*
Portfolio Margin REST API

Access account information, manage margin positions, and trade with Binance Portfolio Margin.
*/

package models

import (
	"encoding/json"

	"github.com/binance/binance-connector-go/common/v2/common"
)

// checks if the QueryAllCurrentCmOpenAlgoOrdersResponse type satisfies the MappedNullable interface at compile time
var _ common.MappedNullable = &QueryAllCurrentCmOpenAlgoOrdersResponse{}

// QueryAllCurrentCmOpenAlgoOrdersResponse struct for QueryAllCurrentCmOpenAlgoOrdersResponse
type QueryAllCurrentCmOpenAlgoOrdersResponse struct {
	Items []QueryAllCurrentCmOpenAlgoOrdersResponseInner
}

// NewQueryAllCurrentCmOpenAlgoOrdersResponse instantiates a new QueryAllCurrentCmOpenAlgoOrdersResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewQueryAllCurrentCmOpenAlgoOrdersResponse() *QueryAllCurrentCmOpenAlgoOrdersResponse {
	this := QueryAllCurrentCmOpenAlgoOrdersResponse{}
	return &this
}

// NewQueryAllCurrentCmOpenAlgoOrdersResponseWithDefaults instantiates a new QueryAllCurrentCmOpenAlgoOrdersResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewQueryAllCurrentCmOpenAlgoOrdersResponseWithDefaults() *QueryAllCurrentCmOpenAlgoOrdersResponse {
	this := QueryAllCurrentCmOpenAlgoOrdersResponse{}
	return &this
}

func (o QueryAllCurrentCmOpenAlgoOrdersResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o QueryAllCurrentCmOpenAlgoOrdersResponse) ToMap() (map[string]interface{}, error) {
	toSerialize := make([]interface{}, len(o.Items))
	for i, item := range o.Items {
		toSerialize[i] = item
	}
	return map[string]interface{}{
		"items": toSerialize,
	}, nil
}

func (o *QueryAllCurrentCmOpenAlgoOrdersResponse) UnmarshalJSON(data []byte) (err error) {
	return json.Unmarshal(data, &o.Items)
}

type NullableQueryAllCurrentCmOpenAlgoOrdersResponse struct {
	value QueryAllCurrentCmOpenAlgoOrdersResponse
	isSet bool
}

func (v NullableQueryAllCurrentCmOpenAlgoOrdersResponse) Get() QueryAllCurrentCmOpenAlgoOrdersResponse {
	return v.value
}

func (v *NullableQueryAllCurrentCmOpenAlgoOrdersResponse) Set(val QueryAllCurrentCmOpenAlgoOrdersResponse) {
	v.value = val
	v.isSet = true
}

func (v NullableQueryAllCurrentCmOpenAlgoOrdersResponse) IsSet() bool {
	return v.isSet
}

func (v *NullableQueryAllCurrentCmOpenAlgoOrdersResponse) Unset() {
	v.value = QueryAllCurrentCmOpenAlgoOrdersResponse{}
	v.isSet = false
}

func NewNullableQueryAllCurrentCmOpenAlgoOrdersResponse(val QueryAllCurrentCmOpenAlgoOrdersResponse) *NullableQueryAllCurrentCmOpenAlgoOrdersResponse {
	return &NullableQueryAllCurrentCmOpenAlgoOrdersResponse{value: val, isSet: true}
}

func (v NullableQueryAllCurrentCmOpenAlgoOrdersResponse) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableQueryAllCurrentCmOpenAlgoOrdersResponse) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
