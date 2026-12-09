# QueryCrossIsolatedMarginCapitalFlowV2Response

## Properties

Name         | Type          | Description.  | Notes
------------ | ------------- | ------------- | -------------
**Rows** | Pointer to [**[]QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner**](QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner.md) |  | [optional] 
**NextFromId** | Pointer to **int64** | The &#x60;id&#x60; to pass as &#x60;fromId&#x60; to fetch the next page.  It is returned when the number of rows in this page equals &#x60;limit&#x60;, i.e. the page is full. It is not returned when the page has fewer rows than &#x60;limit&#x60;.  - **Not returned**: there is no more data. Stop paging. - **Returned**: there may be more data. Request the next page with &#x60;fromId&#x60; set to this value. If the page happened to be the last one and was exactly full, the next request returns an empty &#x60;rows&#x60; array; treat that as the end. | [optional] 

## Methods

### NewQueryCrossIsolatedMarginCapitalFlowV2Response

`func NewQueryCrossIsolatedMarginCapitalFlowV2Response() *QueryCrossIsolatedMarginCapitalFlowV2Response`

NewQueryCrossIsolatedMarginCapitalFlowV2Response instantiates a new QueryCrossIsolatedMarginCapitalFlowV2Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQueryCrossIsolatedMarginCapitalFlowV2ResponseWithDefaults

`func NewQueryCrossIsolatedMarginCapitalFlowV2ResponseWithDefaults() *QueryCrossIsolatedMarginCapitalFlowV2Response`

NewQueryCrossIsolatedMarginCapitalFlowV2ResponseWithDefaults instantiates a new QueryCrossIsolatedMarginCapitalFlowV2Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRows

`func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) GetRows() []QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) GetRowsOk() (*[]QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) SetRows(v []QueryCrossIsolatedMarginCapitalFlowV2ResponseRowsInner)`

SetRows sets Rows field to given value.

### HasRows

`func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) HasRows() bool`

HasRows returns a boolean if a field has been set.

### GetNextFromId

`func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) GetNextFromId() int64`

GetNextFromId returns the NextFromId field if non-nil, zero value otherwise.

### GetNextFromIdOk

`func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) GetNextFromIdOk() (*int64, bool)`

GetNextFromIdOk returns a tuple with the NextFromId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextFromId

`func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) SetNextFromId(v int64)`

SetNextFromId sets NextFromId field to given value.

### HasNextFromId

`func (o *QueryCrossIsolatedMarginCapitalFlowV2Response) HasNextFromId() bool`

HasNextFromId returns a boolean if a field has been set.


[[Back to README]](../README.md)


