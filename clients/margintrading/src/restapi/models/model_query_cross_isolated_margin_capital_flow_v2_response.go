/*
Margin REST API

Access account information, borrow and repay assets, and trade with Binance Margin.
*/

package models

import (
	"encoding/json"

	"github.com/binance/binance-connector-go/common/v2/common"
)

// checks if the QueryCrossIsolatedMarginCapitalFlowV2Response type satisfies the MappedNullable interface at compile time
var _ common.MappedNullable = &QueryCrossIsolatedMarginCapitalFlowV2Response{}

// QueryCrossIsolatedMarginCapitalFlowV2Response struct for QueryCrossIsolatedMarginCapitalFlowV2Response
type QueryCrossIsolatedMarginCapitalFlowV2Response struct {
	Items []QueryCrossIsolatedMarginCapitalFlowResponseInner
}

// NewQueryCrossIsolatedMarginCapitalFlowV2Response instantiates a new QueryCrossIsolatedMarginCapitalFlowV2Response object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewQueryCrossIsolatedMarginCapitalFlowV2Response() *QueryCrossIsolatedMarginCapitalFlowV2Response {
	this := QueryCrossIsolatedMarginCapitalFlowV2Response{}
	return &this
}

// NewQueryCrossIsolatedMarginCapitalFlowV2ResponseWithDefaults instantiates a new QueryCrossIsolatedMarginCapitalFlowV2Response object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewQueryCrossIsolatedMarginCapitalFlowV2ResponseWithDefaults() *QueryCrossIsolatedMarginCapitalFlowV2Response {
	this := QueryCrossIsolatedMarginCapitalFlowV2Response{}
	return &this
}

func (o QueryCrossIsolatedMarginCapitalFlowV2Response) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o QueryCrossIsolatedMarginCapitalFlowV2Response) ToMap() (map[string]interface{}, error) {
	toSerialize := make([]interface{}, len(o.Items))
	for i, item := range o.Items {
		toSerialize[i] = item
	}
	return map[string]interface{}{
		"items": toSerialize,
	}, nil
}

func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) UnmarshalJSON(data []byte) (err error) {
	return json.Unmarshal(data, &o.Items)
}

type NullableQueryCrossIsolatedMarginCapitalFlowV2Response struct {
	value QueryCrossIsolatedMarginCapitalFlowV2Response
	isSet bool
}

func (v NullableQueryCrossIsolatedMarginCapitalFlowV2Response) Get() QueryCrossIsolatedMarginCapitalFlowV2Response {
	return v.value
}

func (v *NullableQueryCrossIsolatedMarginCapitalFlowV2Response) Set(val QueryCrossIsolatedMarginCapitalFlowV2Response) {
	v.value = val
	v.isSet = true
}

func (v NullableQueryCrossIsolatedMarginCapitalFlowV2Response) IsSet() bool {
	return v.isSet
}

func (v *NullableQueryCrossIsolatedMarginCapitalFlowV2Response) Unset() {
	v.value = QueryCrossIsolatedMarginCapitalFlowV2Response{}
	v.isSet = false
}

func NewNullableQueryCrossIsolatedMarginCapitalFlowV2Response(val QueryCrossIsolatedMarginCapitalFlowV2Response) *NullableQueryCrossIsolatedMarginCapitalFlowV2Response {
	return &NullableQueryCrossIsolatedMarginCapitalFlowV2Response{value: val, isSet: true}
}

func (v NullableQueryCrossIsolatedMarginCapitalFlowV2Response) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableQueryCrossIsolatedMarginCapitalFlowV2Response) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
