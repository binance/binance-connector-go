# CheckCollateralRepayRateResponse

## Properties

Name         | Type          | Description.  | Notes
------------ | ------------- | ------------- | -------------
**LoanCoin** | Pointer to **string** |  | [optional] 
**CollateralCoin** | Pointer to **string** |  | [optional] 
**Rate** | Pointer to **string** | rate of collateral coin/loan coin | [optional] 

## Methods

### NewCheckCollateralRepayRateResponse

`func NewCheckCollateralRepayRateResponse() *CheckCollateralRepayRateResponse`

NewCheckCollateralRepayRateResponse instantiates a new CheckCollateralRepayRateResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCheckCollateralRepayRateResponseWithDefaults

`func NewCheckCollateralRepayRateResponseWithDefaults() *CheckCollateralRepayRateResponse`

NewCheckCollateralRepayRateResponseWithDefaults instantiates a new CheckCollateralRepayRateResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLoanCoin

`func (o *CheckCollateralRepayRateResponse) GetLoanCoin() string`

GetLoanCoin returns the LoanCoin field if non-nil, zero value otherwise.

### GetLoanCoinOk

`func (o *CheckCollateralRepayRateResponse) GetLoanCoinOk() (*string, bool)`

GetLoanCoinOk returns a tuple with the LoanCoin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoanCoin

`func (o *CheckCollateralRepayRateResponse) SetLoanCoin(v string)`

SetLoanCoin sets LoanCoin field to given value.

### HasLoanCoin

`func (o *CheckCollateralRepayRateResponse) HasLoanCoin() bool`

HasLoanCoin returns a boolean if a field has been set.

### GetCollateralCoin

`func (o *CheckCollateralRepayRateResponse) GetCollateralCoin() string`

GetCollateralCoin returns the CollateralCoin field if non-nil, zero value otherwise.

### GetCollateralCoinOk

`func (o *CheckCollateralRepayRateResponse) GetCollateralCoinOk() (*string, bool)`

GetCollateralCoinOk returns a tuple with the CollateralCoin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollateralCoin

`func (o *CheckCollateralRepayRateResponse) SetCollateralCoin(v string)`

SetCollateralCoin sets CollateralCoin field to given value.

### HasCollateralCoin

`func (o *CheckCollateralRepayRateResponse) HasCollateralCoin() bool`

HasCollateralCoin returns a boolean if a field has been set.

### GetRate

`func (o *CheckCollateralRepayRateResponse) GetRate() string`

GetRate returns the Rate field if non-nil, zero value otherwise.

### GetRateOk

`func (o *CheckCollateralRepayRateResponse) GetRateOk() (*string, bool)`

GetRateOk returns a tuple with the Rate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRate

`func (o *CheckCollateralRepayRateResponse) SetRate(v string)`

SetRate sets Rate field to given value.

### HasRate

`func (o *CheckCollateralRepayRateResponse) HasRate() bool`

HasRate returns a boolean if a field has been set.


[[Back to README]](../README.md)


