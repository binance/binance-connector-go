/*
Portfolio Margin REST API

Access account information, manage margin positions, and trade with Binance Portfolio Margin.
*/

package models

import (
	"encoding/json"

	"github.com/binance/binance-connector-go/common/v2/common"
)

// checks if the QueryCmAlgoOrderHistoryResponse type satisfies the MappedNullable interface at compile time
var _ common.MappedNullable = &QueryCmAlgoOrderHistoryResponse{}

// QueryCmAlgoOrderHistoryResponse struct for QueryCmAlgoOrderHistoryResponse
type QueryCmAlgoOrderHistoryResponse struct {
	Items []QueryCmAlgoOrderHistoryResponseInner
}

// NewQueryCmAlgoOrderHistoryResponse instantiates a new QueryCmAlgoOrderHistoryResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewQueryCmAlgoOrderHistoryResponse() *QueryCmAlgoOrderHistoryResponse {
	this := QueryCmAlgoOrderHistoryResponse{}
	return &this
}

// NewQueryCmAlgoOrderHistoryResponseWithDefaults instantiates a new QueryCmAlgoOrderHistoryResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewQueryCmAlgoOrderHistoryResponseWithDefaults() *QueryCmAlgoOrderHistoryResponse {
	this := QueryCmAlgoOrderHistoryResponse{}
	return &this
}

func (o QueryCmAlgoOrderHistoryResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o QueryCmAlgoOrderHistoryResponse) ToMap() (map[string]interface{}, error) {
	toSerialize := make([]interface{}, len(o.Items))
	for i, item := range o.Items {
		toSerialize[i] = item
	}
	return map[string]interface{}{
		"items": toSerialize,
	}, nil
}

func (o *QueryCmAlgoOrderHistoryResponse) UnmarshalJSON(data []byte) (err error) {
	return json.Unmarshal(data, &o.Items)
}

type NullableQueryCmAlgoOrderHistoryResponse struct {
	value QueryCmAlgoOrderHistoryResponse
	isSet bool
}

func (v NullableQueryCmAlgoOrderHistoryResponse) Get() QueryCmAlgoOrderHistoryResponse {
	return v.value
}

func (v *NullableQueryCmAlgoOrderHistoryResponse) Set(val QueryCmAlgoOrderHistoryResponse) {
	v.value = val
	v.isSet = true
}

func (v NullableQueryCmAlgoOrderHistoryResponse) IsSet() bool {
	return v.isSet
}

func (v *NullableQueryCmAlgoOrderHistoryResponse) Unset() {
	v.value = QueryCmAlgoOrderHistoryResponse{}
	v.isSet = false
}

func NewNullableQueryCmAlgoOrderHistoryResponse(val QueryCmAlgoOrderHistoryResponse) *NullableQueryCmAlgoOrderHistoryResponse {
	return &NullableQueryCmAlgoOrderHistoryResponse{value: val, isSet: true}
}

func (v NullableQueryCmAlgoOrderHistoryResponse) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableQueryCmAlgoOrderHistoryResponse) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
