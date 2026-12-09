# QueryCrossIsolatedMarginCapitalFlowResponseInner

## Properties

Name         | Type          | Description.  | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int64** | id. | [optional] 
**TranId** | Pointer to **int64** | tran Id. | [optional] 
**Timestamp** | Pointer to **int64** | timestamp. | [optional] 
**Asset** | Pointer to **string** | asset. | [optional] 
**Symbol** | Pointer to **string** | symbol. | [optional] 
**Type** | Pointer to **string** | type. | [optional] 
**Amount** | Pointer to **string** | amount. | [optional] 
**Note** | Pointer to **string** | Note. Only returned when applicable; absent otherwise. | [optional] 

## Methods

### NewQueryCrossIsolatedMarginCapitalFlowResponseInner

`func NewQueryCrossIsolatedMarginCapitalFlowResponseInner() *QueryCrossIsolatedMarginCapitalFlowResponseInner`

NewQueryCrossIsolatedMarginCapitalFlowResponseInner instantiates a new QueryCrossIsolatedMarginCapitalFlowResponseInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQueryCrossIsolatedMarginCapitalFlowResponseInnerWithDefaults

`func NewQueryCrossIsolatedMarginCapitalFlowResponseInnerWithDefaults() *QueryCrossIsolatedMarginCapitalFlowResponseInner`

NewQueryCrossIsolatedMarginCapitalFlowResponseInnerWithDefaults instantiates a new QueryCrossIsolatedMarginCapitalFlowResponseInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) SetId(v int64)`

SetId sets Id field to given value.

### HasId

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) HasId() bool`

HasId returns a boolean if a field has been set.

### GetTranId

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetTranId() int64`

GetTranId returns the TranId field if non-nil, zero value otherwise.

### GetTranIdOk

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetTranIdOk() (*int64, bool)`

GetTranIdOk returns a tuple with the TranId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranId

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) SetTranId(v int64)`

SetTranId sets TranId field to given value.

### HasTranId

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) HasTranId() bool`

HasTranId returns a boolean if a field has been set.

### GetTimestamp

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetAsset

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetAsset() string`

GetAsset returns the Asset field if non-nil, zero value otherwise.

### GetAssetOk

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetAssetOk() (*string, bool)`

GetAssetOk returns a tuple with the Asset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsset

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) SetAsset(v string)`

SetAsset sets Asset field to given value.

### HasAsset

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) HasAsset() bool`

HasAsset returns a boolean if a field has been set.

### GetSymbol

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetSymbol() string`

GetSymbol returns the Symbol field if non-nil, zero value otherwise.

### GetSymbolOk

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetSymbolOk() (*string, bool)`

GetSymbolOk returns a tuple with the Symbol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSymbol

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) SetSymbol(v string)`

SetSymbol sets Symbol field to given value.

### HasSymbol

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) HasSymbol() bool`

HasSymbol returns a boolean if a field has been set.

### GetType

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAmount

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetAmount() string`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetAmountOk() (*string, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) SetAmount(v string)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetNote

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *QueryCrossIsolatedMarginCapitalFlowResponseInner) HasNote() bool`

HasNote returns a boolean if a field has been set.


[[Back to README]](../README.md)


