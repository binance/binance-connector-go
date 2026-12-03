# GetFlexibleLoanLiquidationHistoryResponseRowsInner

## Properties

Name         | Type          | Description.  | Notes
------------ | ------------- | ------------- | -------------
**LoanCoin** | Pointer to **string** |  | [optional] 
**LiquidationDebt** | Pointer to **string** |  | [optional] 
**CollateralCoin** | Pointer to **string** |  | [optional] 
**LiquidationCollateralAmount** | Pointer to **string** |  | [optional] 
**ReturnCollateralAmount** | Pointer to **string** |  | [optional] 
**LiquidationFee** | Pointer to **string** |  | [optional] 
**LiquidationFeeCoin** | Pointer to **string** | Coin in which the liquidation fee is charged. USDT for liquidations from 2026-12-10 onward; the collateral coin for earlier records. | [optional] 
**LiquidationStartingPrice** | Pointer to **string** |  | [optional] 
**LiquidationStartingTime** | Pointer to **int64** |  | [optional] 
**Status** | Pointer to **string** | Liquidating | [optional] 

## Methods

### NewGetFlexibleLoanLiquidationHistoryResponseRowsInner

`func NewGetFlexibleLoanLiquidationHistoryResponseRowsInner() *GetFlexibleLoanLiquidationHistoryResponseRowsInner`

NewGetFlexibleLoanLiquidationHistoryResponseRowsInner instantiates a new GetFlexibleLoanLiquidationHistoryResponseRowsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetFlexibleLoanLiquidationHistoryResponseRowsInnerWithDefaults

`func NewGetFlexibleLoanLiquidationHistoryResponseRowsInnerWithDefaults() *GetFlexibleLoanLiquidationHistoryResponseRowsInner`

NewGetFlexibleLoanLiquidationHistoryResponseRowsInnerWithDefaults instantiates a new GetFlexibleLoanLiquidationHistoryResponseRowsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLoanCoin

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLoanCoin() string`

GetLoanCoin returns the LoanCoin field if non-nil, zero value otherwise.

### GetLoanCoinOk

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLoanCoinOk() (*string, bool)`

GetLoanCoinOk returns a tuple with the LoanCoin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoanCoin

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) SetLoanCoin(v string)`

SetLoanCoin sets LoanCoin field to given value.

### HasLoanCoin

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) HasLoanCoin() bool`

HasLoanCoin returns a boolean if a field has been set.

### GetLiquidationDebt

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationDebt() string`

GetLiquidationDebt returns the LiquidationDebt field if non-nil, zero value otherwise.

### GetLiquidationDebtOk

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationDebtOk() (*string, bool)`

GetLiquidationDebtOk returns a tuple with the LiquidationDebt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiquidationDebt

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) SetLiquidationDebt(v string)`

SetLiquidationDebt sets LiquidationDebt field to given value.

### HasLiquidationDebt

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) HasLiquidationDebt() bool`

HasLiquidationDebt returns a boolean if a field has been set.

### GetCollateralCoin

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetCollateralCoin() string`

GetCollateralCoin returns the CollateralCoin field if non-nil, zero value otherwise.

### GetCollateralCoinOk

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetCollateralCoinOk() (*string, bool)`

GetCollateralCoinOk returns a tuple with the CollateralCoin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollateralCoin

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) SetCollateralCoin(v string)`

SetCollateralCoin sets CollateralCoin field to given value.

### HasCollateralCoin

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) HasCollateralCoin() bool`

HasCollateralCoin returns a boolean if a field has been set.

### GetLiquidationCollateralAmount

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationCollateralAmount() string`

GetLiquidationCollateralAmount returns the LiquidationCollateralAmount field if non-nil, zero value otherwise.

### GetLiquidationCollateralAmountOk

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationCollateralAmountOk() (*string, bool)`

GetLiquidationCollateralAmountOk returns a tuple with the LiquidationCollateralAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiquidationCollateralAmount

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) SetLiquidationCollateralAmount(v string)`

SetLiquidationCollateralAmount sets LiquidationCollateralAmount field to given value.

### HasLiquidationCollateralAmount

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) HasLiquidationCollateralAmount() bool`

HasLiquidationCollateralAmount returns a boolean if a field has been set.

### GetReturnCollateralAmount

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetReturnCollateralAmount() string`

GetReturnCollateralAmount returns the ReturnCollateralAmount field if non-nil, zero value otherwise.

### GetReturnCollateralAmountOk

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetReturnCollateralAmountOk() (*string, bool)`

GetReturnCollateralAmountOk returns a tuple with the ReturnCollateralAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReturnCollateralAmount

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) SetReturnCollateralAmount(v string)`

SetReturnCollateralAmount sets ReturnCollateralAmount field to given value.

### HasReturnCollateralAmount

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) HasReturnCollateralAmount() bool`

HasReturnCollateralAmount returns a boolean if a field has been set.

### GetLiquidationFee

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationFee() string`

GetLiquidationFee returns the LiquidationFee field if non-nil, zero value otherwise.

### GetLiquidationFeeOk

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationFeeOk() (*string, bool)`

GetLiquidationFeeOk returns a tuple with the LiquidationFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiquidationFee

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) SetLiquidationFee(v string)`

SetLiquidationFee sets LiquidationFee field to given value.

### HasLiquidationFee

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) HasLiquidationFee() bool`

HasLiquidationFee returns a boolean if a field has been set.

### GetLiquidationFeeCoin

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationFeeCoin() string`

GetLiquidationFeeCoin returns the LiquidationFeeCoin field if non-nil, zero value otherwise.

### GetLiquidationFeeCoinOk

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationFeeCoinOk() (*string, bool)`

GetLiquidationFeeCoinOk returns a tuple with the LiquidationFeeCoin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiquidationFeeCoin

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) SetLiquidationFeeCoin(v string)`

SetLiquidationFeeCoin sets LiquidationFeeCoin field to given value.

### HasLiquidationFeeCoin

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) HasLiquidationFeeCoin() bool`

HasLiquidationFeeCoin returns a boolean if a field has been set.

### GetLiquidationStartingPrice

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationStartingPrice() string`

GetLiquidationStartingPrice returns the LiquidationStartingPrice field if non-nil, zero value otherwise.

### GetLiquidationStartingPriceOk

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationStartingPriceOk() (*string, bool)`

GetLiquidationStartingPriceOk returns a tuple with the LiquidationStartingPrice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiquidationStartingPrice

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) SetLiquidationStartingPrice(v string)`

SetLiquidationStartingPrice sets LiquidationStartingPrice field to given value.

### HasLiquidationStartingPrice

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) HasLiquidationStartingPrice() bool`

HasLiquidationStartingPrice returns a boolean if a field has been set.

### GetLiquidationStartingTime

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationStartingTime() int64`

GetLiquidationStartingTime returns the LiquidationStartingTime field if non-nil, zero value otherwise.

### GetLiquidationStartingTimeOk

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetLiquidationStartingTimeOk() (*int64, bool)`

GetLiquidationStartingTimeOk returns a tuple with the LiquidationStartingTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiquidationStartingTime

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) SetLiquidationStartingTime(v int64)`

SetLiquidationStartingTime sets LiquidationStartingTime field to given value.

### HasLiquidationStartingTime

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) HasLiquidationStartingTime() bool`

HasLiquidationStartingTime returns a boolean if a field has been set.

### GetStatus

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *GetFlexibleLoanLiquidationHistoryResponseRowsInner) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to README]](../README.md)


