# QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner

## Properties

Name         | Type          | Description.  | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int64** | id. | [optional] 
**TranId** | Pointer to **int64** | tran Id. | [optional] 
**Timestamp** | Pointer to **int64** | timestamp. | [optional] 
**Asset** | Pointer to **string** | asset. | [optional] 
**Symbol** | Pointer to **string** | Trading pair. Only returned for isolated margin. | [optional] 
**Type** | Pointer to **string** | type. | [optional] 
**Amount** | Pointer to **string** | amount. | [optional] 
**Note** | Pointer to **string** | Note. Only returned when applicable; absent otherwise. | [optional] 

## Methods

### NewQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner

`func NewQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner() *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner`

NewQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner instantiates a new QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInnerWithDefaults

`func NewQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInnerWithDefaults() *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner`

NewQueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInnerWithDefaults instantiates a new QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetId(v int64)`

SetId sets Id field to given value.

### HasId

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasId() bool`

HasId returns a boolean if a field has been set.

### GetTranId

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetTranId() int64`

GetTranId returns the TranId field if non-nil, zero value otherwise.

### GetTranIdOk

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetTranIdOk() (*int64, bool)`

GetTranIdOk returns a tuple with the TranId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranId

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetTranId(v int64)`

SetTranId sets TranId field to given value.

### HasTranId

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasTranId() bool`

HasTranId returns a boolean if a field has been set.

### GetTimestamp

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetAsset

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetAsset() string`

GetAsset returns the Asset field if non-nil, zero value otherwise.

### GetAssetOk

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetAssetOk() (*string, bool)`

GetAssetOk returns a tuple with the Asset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsset

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetAsset(v string)`

SetAsset sets Asset field to given value.

### HasAsset

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasAsset() bool`

HasAsset returns a boolean if a field has been set.

### GetSymbol

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetSymbol() string`

GetSymbol returns the Symbol field if non-nil, zero value otherwise.

### GetSymbolOk

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetSymbolOk() (*string, bool)`

GetSymbolOk returns a tuple with the Symbol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSymbol

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetSymbol(v string)`

SetSymbol sets Symbol field to given value.

### HasSymbol

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasSymbol() bool`

HasSymbol returns a boolean if a field has been set.

### GetType

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasType() bool`

HasType returns a boolean if a field has been set.

### GetAmount

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetAmount() string`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetAmountOk() (*string, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetAmount(v string)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetNote

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner) HasNote() bool`

HasNote returns a boolean if a field has been set.


[[Back to README]](../README.md)


