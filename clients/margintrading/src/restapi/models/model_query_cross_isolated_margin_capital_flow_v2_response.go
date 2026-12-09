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
	Rows []QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner `json:"rows,omitempty"`
	// The `id` to pass as `fromId` to fetch the next page.  It is returned when the number of rows in this page equals `limit`, i.e. the page is full. It is not returned when the page has fewer rows than `limit`.  - **Not returned**: there is no more data. Stop paging. - **Returned**: there may be more data. Request the next page with `fromId` set to this value. If the page happened to be the last one and was exactly full, the next request returns an empty `rows` array; treat that as the end.
	NextFromId           *int64 `json:"nextFromId,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _QueryCrossIsolatedMarginCapitalFlowV2Response QueryCrossIsolatedMarginCapitalFlowV2Response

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

// GetRows returns the Rows field value if set, zero value otherwise.
func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) GetRows() []QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner {
	if o == nil || common.IsNil(o.Rows) {
		var ret []QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner
		return ret
	}
	return o.Rows
}

// GetRowsOk returns a tuple with the Rows field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) GetRowsOk() ([]QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner, bool) {
	if o == nil || common.IsNil(o.Rows) {
		return nil, false
	}
	return o.Rows, true
}

// HasRows returns a boolean if a field has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) HasRows() bool {
	if o != nil && !common.IsNil(o.Rows) {
		return true
	}

	return false
}

// SetRows gets a reference to the given []QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner and assigns it to the Rows field.
func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) SetRows(v []QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) {
	o.Rows = v
}

// GetNextFromId returns the NextFromId field value if set, zero value otherwise.
func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) GetNextFromId() int64 {
	if o == nil || common.IsNil(o.NextFromId) {
		var ret int64
		return ret
	}
	return *o.NextFromId
}

// GetNextFromIdOk returns a tuple with the NextFromId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) GetNextFromIdOk() (*int64, bool) {
	if o == nil || common.IsNil(o.NextFromId) {
		return nil, false
	}
	return o.NextFromId, true
}

// HasNextFromId returns a boolean if a field has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) HasNextFromId() bool {
	if o != nil && !common.IsNil(o.NextFromId) {
		return true
	}

	return false
}

// SetNextFromId gets a reference to the given int64 and assigns it to the NextFromId field.
func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) SetNextFromId(v int64) {
	o.NextFromId = &v
}

func (o QueryCrossIsolatedMarginCapitalFlowV2Response) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o QueryCrossIsolatedMarginCapitalFlowV2Response) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !common.IsNil(o.Rows) {
		toSerialize["rows"] = o.Rows
	}
	if !common.IsNil(o.NextFromId) {
		toSerialize["nextFromId"] = o.NextFromId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) UnmarshalJSON(data []byte) (err error) {
	varQueryCrossIsolatedMarginCapitalFlowV2Response := _QueryCrossIsolatedMarginCapitalFlowV2Response{}

	err = json.Unmarshal(data, &varQueryCrossIsolatedMarginCapitalFlowV2Response)

	if err != nil {
		return err
	}

	*o = QueryCrossIsolatedMarginCapitalFlowV2Response(varQueryCrossIsolatedMarginCapitalFlowV2Response)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "rows")
		delete(additionalProperties, "nextFromId")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableQueryCrossIsolatedMarginCapitalFlowV2Response struct {
	value *QueryCrossIsolatedMarginCapitalFlowV2Response
	isSet bool
}

func (v NullableQueryCrossIsolatedMarginCapitalFlowV2Response) Get() *QueryCrossIsolatedMarginCapitalFlowV2Response {
	return v.value
}

func (v *NullableQueryCrossIsolatedMarginCapitalFlowV2Response) Set(val *QueryCrossIsolatedMarginCapitalFlowV2Response) {
	v.value = val
	v.isSet = true
}

func (v NullableQueryCrossIsolatedMarginCapitalFlowV2Response) IsSet() bool {
	return v.isSet
}

func (v *NullableQueryCrossIsolatedMarginCapitalFlowV2Response) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableQueryCrossIsolatedMarginCapitalFlowV2Response(val *QueryCrossIsolatedMarginCapitalFlowV2Response) *NullableQueryCrossIsolatedMarginCapitalFlowV2Response {
	return &NullableQueryCrossIsolatedMarginCapitalFlowV2Response{value: val, isSet: true}
}

func (v NullableQueryCrossIsolatedMarginCapitalFlowV2Response) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableQueryCrossIsolatedMarginCapitalFlowV2Response) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
