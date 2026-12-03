# TradingSessionStreamResponse

## Properties

Name         | Type          | Description.  | Notes
------------ | ------------- | ------------- | -------------
**E** | Pointer to **string** | Event type, can also be CommodityUpdate, KR_EquityUpdate, HK_EquityUpdate, CN_EquityUpdate, TW_EquityUpdate or FXUpdate | [optional] 
**E** | Pointer to **int64** | Event time | [optional] 
**T** | Pointer to **int64** | Session start time | [optional] 
**T** | Pointer to **int64** | Session end time | [optional] 
**S** | Pointer to **string** | Session type | [optional] 

## Methods

### NewTradingSessionStreamResponse

`func NewTradingSessionStreamResponse() *TradingSessionStreamResponse`

NewTradingSessionStreamResponse instantiates a new TradingSessionStreamResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTradingSessionStreamResponseWithDefaults

`func NewTradingSessionStreamResponseWithDefaults() *TradingSessionStreamResponse`

NewTradingSessionStreamResponseWithDefaults instantiates a new TradingSessionStreamResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetE

`func (o *TradingSessionStreamResponse) GetE() string`

GetE returns the E field if non-nil, zero value otherwise.

### GetEOk

`func (o *TradingSessionStreamResponse) GetEOk() (*string, bool)`

GetEOk returns a tuple with the E field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetE

`func (o *TradingSessionStreamResponse) SetE(v string)`

SetE sets E field to given value.

### HasE

`func (o *TradingSessionStreamResponse) HasE() bool`

HasE returns a boolean if a field has been set.

### GetE

`func (o *TradingSessionStreamResponse) GetE() int64`

GetE returns the E field if non-nil, zero value otherwise.

### GetEOk

`func (o *TradingSessionStreamResponse) GetEOk() (*int64, bool)`

GetEOk returns a tuple with the E field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetE

`func (o *TradingSessionStreamResponse) SetE(v int64)`

SetE sets E field to given value.

### HasE

`func (o *TradingSessionStreamResponse) HasE() bool`

HasE returns a boolean if a field has been set.

### GetT

`func (o *TradingSessionStreamResponse) GetT() int64`

GetT returns the T field if non-nil, zero value otherwise.

### GetTOk

`func (o *TradingSessionStreamResponse) GetTOk() (*int64, bool)`

GetTOk returns a tuple with the T field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetT

`func (o *TradingSessionStreamResponse) SetT(v int64)`

SetT sets T field to given value.

### HasT

`func (o *TradingSessionStreamResponse) HasT() bool`

HasT returns a boolean if a field has been set.

### GetT

`func (o *TradingSessionStreamResponse) GetT() int64`

GetT returns the T field if non-nil, zero value otherwise.

### GetTOk

`func (o *TradingSessionStreamResponse) GetTOk() (*int64, bool)`

GetTOk returns a tuple with the T field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetT

`func (o *TradingSessionStreamResponse) SetT(v int64)`

SetT sets T field to given value.

### HasT

`func (o *TradingSessionStreamResponse) HasT() bool`

HasT returns a boolean if a field has been set.

### GetS

`func (o *TradingSessionStreamResponse) GetS() string`

GetS returns the S field if non-nil, zero value otherwise.

### GetSOk

`func (o *TradingSessionStreamResponse) GetSOk() (*string, bool)`

GetSOk returns a tuple with the S field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetS

`func (o *TradingSessionStreamResponse) SetS(v string)`

SetS sets S field to given value.

### HasS

`func (o *TradingSessionStreamResponse) HasS() bool`

HasS returns a boolean if a field has been set.


[[Back to README]](../README.md)


