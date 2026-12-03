/*
Futures (USDⓈ-M) REST API

Access market data, manage accounts, and trade USDⓈ-M perpetual futures.
*/

package models

import (
	"encoding/json"

	"github.com/binance/binance-connector-go/common/v2/common"
)

// checks if the TradingScheduleResponseMarketSchedules type satisfies the MappedNullable interface at compile time
var _ common.MappedNullable = &TradingScheduleResponseMarketSchedules{}

// TradingScheduleResponseMarketSchedules struct for TradingScheduleResponseMarketSchedules
type TradingScheduleResponseMarketSchedules struct {
	EQUITY               *TradingScheduleResponseMarketSchedulesEQUITY    `json:"EQUITY,omitempty"`
	COMMODITY            *TradingScheduleResponseMarketSchedulesCOMMODITY `json:"COMMODITY,omitempty"`
	KR_EQUITY            *TradingScheduleResponseMarketSchedulesKREQUITY  `json:"KR_EQUITY,omitempty"`
	HK_EQUITY            *TradingScheduleResponseMarketSchedulesHKEQUITY  `json:"HK_EQUITY,omitempty"`
	CN_EQUITY            *TradingScheduleResponseMarketSchedulesHKEQUITY  `json:"CN_EQUITY,omitempty"`
	TW_EQUITY            *TradingScheduleResponseMarketSchedulesHKEQUITY  `json:"TW_EQUITY,omitempty"`
	FX                   *TradingScheduleResponseMarketSchedulesFX        `json:"FX,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _TradingScheduleResponseMarketSchedules TradingScheduleResponseMarketSchedules

// NewTradingScheduleResponseMarketSchedules instantiates a new TradingScheduleResponseMarketSchedules object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewTradingScheduleResponseMarketSchedules() *TradingScheduleResponseMarketSchedules {
	this := TradingScheduleResponseMarketSchedules{}
	return &this
}

// NewTradingScheduleResponseMarketSchedulesWithDefaults instantiates a new TradingScheduleResponseMarketSchedules object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewTradingScheduleResponseMarketSchedulesWithDefaults() *TradingScheduleResponseMarketSchedules {
	this := TradingScheduleResponseMarketSchedules{}
	return &this
}

// GetEQUITY returns the EQUITY field value if set, zero value otherwise.
func (o *TradingScheduleResponseMarketSchedules) GetEQUITY() TradingScheduleResponseMarketSchedulesEQUITY {
	if o == nil || common.IsNil(o.EQUITY) {
		var ret TradingScheduleResponseMarketSchedulesEQUITY
		return ret
	}
	return *o.EQUITY
}

// GetEQUITYOk returns a tuple with the EQUITY field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TradingScheduleResponseMarketSchedules) GetEQUITYOk() (*TradingScheduleResponseMarketSchedulesEQUITY, bool) {
	if o == nil || common.IsNil(o.EQUITY) {
		return nil, false
	}
	return o.EQUITY, true
}

// HasEQUITY returns a boolean if a field has been set.
func (o *TradingScheduleResponseMarketSchedules) HasEQUITY() bool {
	if o != nil && !common.IsNil(o.EQUITY) {
		return true
	}

	return false
}

// SetEQUITY gets a reference to the given TradingScheduleResponseMarketSchedulesEQUITY and assigns it to the EQUITY field.
func (o *TradingScheduleResponseMarketSchedules) SetEQUITY(v TradingScheduleResponseMarketSchedulesEQUITY) {
	o.EQUITY = &v
}

// GetCOMMODITY returns the COMMODITY field value if set, zero value otherwise.
func (o *TradingScheduleResponseMarketSchedules) GetCOMMODITY() TradingScheduleResponseMarketSchedulesCOMMODITY {
	if o == nil || common.IsNil(o.COMMODITY) {
		var ret TradingScheduleResponseMarketSchedulesCOMMODITY
		return ret
	}
	return *o.COMMODITY
}

// GetCOMMODITYOk returns a tuple with the COMMODITY field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TradingScheduleResponseMarketSchedules) GetCOMMODITYOk() (*TradingScheduleResponseMarketSchedulesCOMMODITY, bool) {
	if o == nil || common.IsNil(o.COMMODITY) {
		return nil, false
	}
	return o.COMMODITY, true
}

// HasCOMMODITY returns a boolean if a field has been set.
func (o *TradingScheduleResponseMarketSchedules) HasCOMMODITY() bool {
	if o != nil && !common.IsNil(o.COMMODITY) {
		return true
	}

	return false
}

// SetCOMMODITY gets a reference to the given TradingScheduleResponseMarketSchedulesCOMMODITY and assigns it to the COMMODITY field.
func (o *TradingScheduleResponseMarketSchedules) SetCOMMODITY(v TradingScheduleResponseMarketSchedulesCOMMODITY) {
	o.COMMODITY = &v
}

// GetKR_EQUITY returns the KR_EQUITY field value if set, zero value otherwise.
func (o *TradingScheduleResponseMarketSchedules) GetKR_EQUITY() TradingScheduleResponseMarketSchedulesKREQUITY {
	if o == nil || common.IsNil(o.KR_EQUITY) {
		var ret TradingScheduleResponseMarketSchedulesKREQUITY
		return ret
	}
	return *o.KR_EQUITY
}

// GetKR_EQUITYOk returns a tuple with the KR_EQUITY field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TradingScheduleResponseMarketSchedules) GetKR_EQUITYOk() (*TradingScheduleResponseMarketSchedulesKREQUITY, bool) {
	if o == nil || common.IsNil(o.KR_EQUITY) {
		return nil, false
	}
	return o.KR_EQUITY, true
}

// HasKR_EQUITY returns a boolean if a field has been set.
func (o *TradingScheduleResponseMarketSchedules) HasKR_EQUITY() bool {
	if o != nil && !common.IsNil(o.KR_EQUITY) {
		return true
	}

	return false
}

// SetKR_EQUITY gets a reference to the given TradingScheduleResponseMarketSchedulesKREQUITY and assigns it to the KR_EQUITY field.
func (o *TradingScheduleResponseMarketSchedules) SetKR_EQUITY(v TradingScheduleResponseMarketSchedulesKREQUITY) {
	o.KR_EQUITY = &v
}

// GetHK_EQUITY returns the HK_EQUITY field value if set, zero value otherwise.
func (o *TradingScheduleResponseMarketSchedules) GetHK_EQUITY() TradingScheduleResponseMarketSchedulesHKEQUITY {
	if o == nil || common.IsNil(o.HK_EQUITY) {
		var ret TradingScheduleResponseMarketSchedulesHKEQUITY
		return ret
	}
	return *o.HK_EQUITY
}

// GetHK_EQUITYOk returns a tuple with the HK_EQUITY field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TradingScheduleResponseMarketSchedules) GetHK_EQUITYOk() (*TradingScheduleResponseMarketSchedulesHKEQUITY, bool) {
	if o == nil || common.IsNil(o.HK_EQUITY) {
		return nil, false
	}
	return o.HK_EQUITY, true
}

// HasHK_EQUITY returns a boolean if a field has been set.
func (o *TradingScheduleResponseMarketSchedules) HasHK_EQUITY() bool {
	if o != nil && !common.IsNil(o.HK_EQUITY) {
		return true
	}

	return false
}

// SetHK_EQUITY gets a reference to the given TradingScheduleResponseMarketSchedulesHKEQUITY and assigns it to the HK_EQUITY field.
func (o *TradingScheduleResponseMarketSchedules) SetHK_EQUITY(v TradingScheduleResponseMarketSchedulesHKEQUITY) {
	o.HK_EQUITY = &v
}

// GetCN_EQUITY returns the CN_EQUITY field value if set, zero value otherwise.
func (o *TradingScheduleResponseMarketSchedules) GetCN_EQUITY() TradingScheduleResponseMarketSchedulesHKEQUITY {
	if o == nil || common.IsNil(o.CN_EQUITY) {
		var ret TradingScheduleResponseMarketSchedulesHKEQUITY
		return ret
	}
	return *o.CN_EQUITY
}

// GetCN_EQUITYOk returns a tuple with the CN_EQUITY field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TradingScheduleResponseMarketSchedules) GetCN_EQUITYOk() (*TradingScheduleResponseMarketSchedulesHKEQUITY, bool) {
	if o == nil || common.IsNil(o.CN_EQUITY) {
		return nil, false
	}
	return o.CN_EQUITY, true
}

// HasCN_EQUITY returns a boolean if a field has been set.
func (o *TradingScheduleResponseMarketSchedules) HasCN_EQUITY() bool {
	if o != nil && !common.IsNil(o.CN_EQUITY) {
		return true
	}

	return false
}

// SetCN_EQUITY gets a reference to the given TradingScheduleResponseMarketSchedulesHKEQUITY and assigns it to the CN_EQUITY field.
func (o *TradingScheduleResponseMarketSchedules) SetCN_EQUITY(v TradingScheduleResponseMarketSchedulesHKEQUITY) {
	o.CN_EQUITY = &v
}

// GetTW_EQUITY returns the TW_EQUITY field value if set, zero value otherwise.
func (o *TradingScheduleResponseMarketSchedules) GetTW_EQUITY() TradingScheduleResponseMarketSchedulesHKEQUITY {
	if o == nil || common.IsNil(o.TW_EQUITY) {
		var ret TradingScheduleResponseMarketSchedulesHKEQUITY
		return ret
	}
	return *o.TW_EQUITY
}

// GetTW_EQUITYOk returns a tuple with the TW_EQUITY field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TradingScheduleResponseMarketSchedules) GetTW_EQUITYOk() (*TradingScheduleResponseMarketSchedulesHKEQUITY, bool) {
	if o == nil || common.IsNil(o.TW_EQUITY) {
		return nil, false
	}
	return o.TW_EQUITY, true
}

// HasTW_EQUITY returns a boolean if a field has been set.
func (o *TradingScheduleResponseMarketSchedules) HasTW_EQUITY() bool {
	if o != nil && !common.IsNil(o.TW_EQUITY) {
		return true
	}

	return false
}

// SetTW_EQUITY gets a reference to the given TradingScheduleResponseMarketSchedulesHKEQUITY and assigns it to the TW_EQUITY field.
func (o *TradingScheduleResponseMarketSchedules) SetTW_EQUITY(v TradingScheduleResponseMarketSchedulesHKEQUITY) {
	o.TW_EQUITY = &v
}

// GetFX returns the FX field value if set, zero value otherwise.
func (o *TradingScheduleResponseMarketSchedules) GetFX() TradingScheduleResponseMarketSchedulesFX {
	if o == nil || common.IsNil(o.FX) {
		var ret TradingScheduleResponseMarketSchedulesFX
		return ret
	}
	return *o.FX
}

// GetFXOk returns a tuple with the FX field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TradingScheduleResponseMarketSchedules) GetFXOk() (*TradingScheduleResponseMarketSchedulesFX, bool) {
	if o == nil || common.IsNil(o.FX) {
		return nil, false
	}
	return o.FX, true
}

// HasFX returns a boolean if a field has been set.
func (o *TradingScheduleResponseMarketSchedules) HasFX() bool {
	if o != nil && !common.IsNil(o.FX) {
		return true
	}

	return false
}

// SetFX gets a reference to the given TradingScheduleResponseMarketSchedulesFX and assigns it to the FX field.
func (o *TradingScheduleResponseMarketSchedules) SetFX(v TradingScheduleResponseMarketSchedulesFX) {
	o.FX = &v
}

func (o TradingScheduleResponseMarketSchedules) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o TradingScheduleResponseMarketSchedules) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !common.IsNil(o.EQUITY) {
		toSerialize["EQUITY"] = o.EQUITY
	}
	if !common.IsNil(o.COMMODITY) {
		toSerialize["COMMODITY"] = o.COMMODITY
	}
	if !common.IsNil(o.KR_EQUITY) {
		toSerialize["KR_EQUITY"] = o.KR_EQUITY
	}
	if !common.IsNil(o.HK_EQUITY) {
		toSerialize["HK_EQUITY"] = o.HK_EQUITY
	}
	if !common.IsNil(o.CN_EQUITY) {
		toSerialize["CN_EQUITY"] = o.CN_EQUITY
	}
	if !common.IsNil(o.TW_EQUITY) {
		toSerialize["TW_EQUITY"] = o.TW_EQUITY
	}
	if !common.IsNil(o.FX) {
		toSerialize["FX"] = o.FX
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *TradingScheduleResponseMarketSchedules) UnmarshalJSON(data []byte) (err error) {
	varTradingScheduleResponseMarketSchedules := _TradingScheduleResponseMarketSchedules{}

	err = json.Unmarshal(data, &varTradingScheduleResponseMarketSchedules)

	if err != nil {
		return err
	}

	*o = TradingScheduleResponseMarketSchedules(varTradingScheduleResponseMarketSchedules)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "EQUITY")
		delete(additionalProperties, "COMMODITY")
		delete(additionalProperties, "KR_EQUITY")
		delete(additionalProperties, "HK_EQUITY")
		delete(additionalProperties, "CN_EQUITY")
		delete(additionalProperties, "TW_EQUITY")
		delete(additionalProperties, "FX")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableTradingScheduleResponseMarketSchedules struct {
	value *TradingScheduleResponseMarketSchedules
	isSet bool
}

func (v NullableTradingScheduleResponseMarketSchedules) Get() *TradingScheduleResponseMarketSchedules {
	return v.value
}

func (v *NullableTradingScheduleResponseMarketSchedules) Set(val *TradingScheduleResponseMarketSchedules) {
	v.value = val
	v.isSet = true
}

func (v NullableTradingScheduleResponseMarketSchedules) IsSet() bool {
	return v.isSet
}

func (v *NullableTradingScheduleResponseMarketSchedules) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableTradingScheduleResponseMarketSchedules(val *TradingScheduleResponseMarketSchedules) *NullableTradingScheduleResponseMarketSchedules {
	return &NullableTradingScheduleResponseMarketSchedules{value: val, isSet: true}
}

func (v NullableTradingScheduleResponseMarketSchedules) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableTradingScheduleResponseMarketSchedules) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
