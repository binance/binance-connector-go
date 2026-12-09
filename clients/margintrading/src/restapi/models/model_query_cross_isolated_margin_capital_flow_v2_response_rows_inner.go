/*
Margin REST API

Access account information, borrow and repay assets, and trade with Binance Margin.
*/

package models

import (
	"encoding/json"

	"github.com/binance/binance-connector-go/common/v2/common"
)

// checks if the QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner type satisfies the MappedNullable interface at compile time
var _ common.MappedNullable = &QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner{}

// QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner struct for QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner
type QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner struct {
	// id.
	Id *int64 `json:"id,omitempty"`
	// tran Id.
	TranId *int64 `json:"tranId,omitempty"`
	// timestamp.
	Timestamp *int64 `json:"timestamp,omitempty"`
	// asset.
	Asset *string `json:"asset,omitempty"`
	// Trading pair. Only returned for isolated margin.
	Symbol *string `json:"symbol,omitempty"`
	// type.
	Type *string `json:"type,omitempty"`
	// amount.
	Amount *string `json:"amount,omitempty"`
	// Note. Only returned when applicable; absent otherwise.
	Note                 *string `json:"note,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner

// NewQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner instantiates a new QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner() *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner {
	this := QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner{}
	return &this
}

// NewQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInnerWithDefaults instantiates a new QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInnerWithDefaults() *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner {
	this := QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetId() int64 {
	if o == nil || common.IsNil(o.Id) {
		var ret int64
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetIdOk() (*int64, bool) {
	if o == nil || common.IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasId() bool {
	if o != nil && !common.IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given int64 and assigns it to the Id field.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetId(v int64) {
	o.Id = &v
}

// GetTranId returns the TranId field value if set, zero value otherwise.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetTranId() int64 {
	if o == nil || common.IsNil(o.TranId) {
		var ret int64
		return ret
	}
	return *o.TranId
}

// GetTranIdOk returns a tuple with the TranId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetTranIdOk() (*int64, bool) {
	if o == nil || common.IsNil(o.TranId) {
		return nil, false
	}
	return o.TranId, true
}

// HasTranId returns a boolean if a field has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasTranId() bool {
	if o != nil && !common.IsNil(o.TranId) {
		return true
	}

	return false
}

// SetTranId gets a reference to the given int64 and assigns it to the TranId field.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetTranId(v int64) {
	o.TranId = &v
}

// GetTimestamp returns the Timestamp field value if set, zero value otherwise.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetTimestamp() int64 {
	if o == nil || common.IsNil(o.Timestamp) {
		var ret int64
		return ret
	}
	return *o.Timestamp
}

// GetTimestampOk returns a tuple with the Timestamp field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetTimestampOk() (*int64, bool) {
	if o == nil || common.IsNil(o.Timestamp) {
		return nil, false
	}
	return o.Timestamp, true
}

// HasTimestamp returns a boolean if a field has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasTimestamp() bool {
	if o != nil && !common.IsNil(o.Timestamp) {
		return true
	}

	return false
}

// SetTimestamp gets a reference to the given int64 and assigns it to the Timestamp field.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetTimestamp(v int64) {
	o.Timestamp = &v
}

// GetAsset returns the Asset field value if set, zero value otherwise.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetAsset() string {
	if o == nil || common.IsNil(o.Asset) {
		var ret string
		return ret
	}
	return *o.Asset
}

// GetAssetOk returns a tuple with the Asset field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetAssetOk() (*string, bool) {
	if o == nil || common.IsNil(o.Asset) {
		return nil, false
	}
	return o.Asset, true
}

// HasAsset returns a boolean if a field has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasAsset() bool {
	if o != nil && !common.IsNil(o.Asset) {
		return true
	}

	return false
}

// SetAsset gets a reference to the given string and assigns it to the Asset field.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetAsset(v string) {
	o.Asset = &v
}

// GetSymbol returns the Symbol field value if set, zero value otherwise.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetSymbol() string {
	if o == nil || common.IsNil(o.Symbol) {
		var ret string
		return ret
	}
	return *o.Symbol
}

// GetSymbolOk returns a tuple with the Symbol field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetSymbolOk() (*string, bool) {
	if o == nil || common.IsNil(o.Symbol) {
		return nil, false
	}
	return o.Symbol, true
}

// HasSymbol returns a boolean if a field has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasSymbol() bool {
	if o != nil && !common.IsNil(o.Symbol) {
		return true
	}

	return false
}

// SetSymbol gets a reference to the given string and assigns it to the Symbol field.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetSymbol(v string) {
	o.Symbol = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetType() string {
	if o == nil || common.IsNil(o.Type) {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetTypeOk() (*string, bool) {
	if o == nil || common.IsNil(o.Type) {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasType() bool {
	if o != nil && !common.IsNil(o.Type) {
		return true
	}

	return false
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetType(v string) {
	o.Type = &v
}

// GetAmount returns the Amount field value if set, zero value otherwise.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetAmount() string {
	if o == nil || common.IsNil(o.Amount) {
		var ret string
		return ret
	}
	return *o.Amount
}

// GetAmountOk returns a tuple with the Amount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetAmountOk() (*string, bool) {
	if o == nil || common.IsNil(o.Amount) {
		return nil, false
	}
	return o.Amount, true
}

// HasAmount returns a boolean if a field has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasAmount() bool {
	if o != nil && !common.IsNil(o.Amount) {
		return true
	}

	return false
}

// SetAmount gets a reference to the given string and assigns it to the Amount field.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetAmount(v string) {
	o.Amount = &v
}

// GetNote returns the Note field value if set, zero value otherwise.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetNote() string {
	if o == nil || common.IsNil(o.Note) {
		var ret string
		return ret
	}
	return *o.Note
}

// GetNoteOk returns a tuple with the Note field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetNoteOk() (*string, bool) {
	if o == nil || common.IsNil(o.Note) {
		return nil, false
	}
	return o.Note, true
}

// HasNote returns a boolean if a field has been set.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasNote() bool {
	if o != nil && !common.IsNil(o.Note) {
		return true
	}

	return false
}

// SetNote gets a reference to the given string and assigns it to the Note field.
func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetNote(v string) {
	o.Note = &v
}

func (o QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !common.IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !common.IsNil(o.TranId) {
		toSerialize["tranId"] = o.TranId
	}
	if !common.IsNil(o.Timestamp) {
		toSerialize["timestamp"] = o.Timestamp
	}
	if !common.IsNil(o.Asset) {
		toSerialize["asset"] = o.Asset
	}
	if !common.IsNil(o.Symbol) {
		toSerialize["symbol"] = o.Symbol
	}
	if !common.IsNil(o.Type) {
		toSerialize["type"] = o.Type
	}
	if !common.IsNil(o.Amount) {
		toSerialize["amount"] = o.Amount
	}
	if !common.IsNil(o.Note) {
		toSerialize["note"] = o.Note
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) UnmarshalJSON(data []byte) (err error) {
	varQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner := _QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner{}

	err = json.Unmarshal(data, &varQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner)

	if err != nil {
		return err
	}

	*o = QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner(varQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "id")
		delete(additionalProperties, "tranId")
		delete(additionalProperties, "timestamp")
		delete(additionalProperties, "asset")
		delete(additionalProperties, "symbol")
		delete(additionalProperties, "type")
		delete(additionalProperties, "amount")
		delete(additionalProperties, "note")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner struct {
	value *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner
	isSet bool
}

func (v NullableQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) Get() *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner {
	return v.value
}

func (v *NullableQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) Set(val *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) {
	v.value = val
	v.isSet = true
}

func (v NullableQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) IsSet() bool {
	return v.isSet
}

func (v *NullableQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner(val *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) *NullableQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner {
	return &NullableQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner{value: val, isSet: true}
}

func (v NullableQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
