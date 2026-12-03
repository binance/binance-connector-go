/*
Margin REST API

Access account information, borrow and repay assets, and trade with Binance Margin.
*/

package binancemargintradingrestapi

import (
	"context"
	"net/http"
	"net/url"

	"github.com/binance/binance-connector-go/clients/margintrading/src/restapi/models"
	"github.com/binance/binance-connector-go/common/v2/common"
)

// AccountAPIService AccountAPI Service
type AccountAPIService Service

type ApiAdjustCrossMarginMaxLeverageRequest struct {
	ctx         context.Context
	ApiService  *AccountAPIService
	maxLeverage *int64
}

// Can only adjust 3 , 5 or 10，Example: maxLeverage &#x3D; 5 or 3 for Cross Margin Classic; maxLeverage&#x3D;10 for Cross Margin Pro 10x leverage or 20x if compliance allows.
func (r ApiAdjustCrossMarginMaxLeverageRequest) MaxLeverage(maxLeverage int64) ApiAdjustCrossMarginMaxLeverageRequest {
	r.maxLeverage = &maxLeverage
	return r
}

func (r ApiAdjustCrossMarginMaxLeverageRequest) Execute() (*common.RestApiResponse[models.AdjustCrossMarginMaxLeverageResponse], error) {
	return r.ApiService.AdjustCrossMarginMaxLeverageExecute(r)
}

/*
AdjustCrossMarginMaxLeverage Adjust cross margin max leverage (USER_DATA)
Post /sapi/v1/margin/max-leverage

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#adjust-cross-margin-max-leverage

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param maxLeverage -  Can only adjust 3 , 5 or 10，Example: maxLeverage = 5 or 3 for Cross Margin Classic; maxLeverage=10 for Cross Margin Pro 10x leverage or 20x if compliance allows.
@return ApiAdjustCrossMarginMaxLeverageRequest
*/
func (a *AccountAPIService) AdjustCrossMarginMaxLeverage(ctx context.Context) ApiAdjustCrossMarginMaxLeverageRequest {
	return ApiAdjustCrossMarginMaxLeverageRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return AdjustCrossMarginMaxLeverageResponse
func (a *AccountAPIService) AdjustCrossMarginMaxLeverageExecute(r ApiAdjustCrossMarginMaxLeverageRequest) (*common.RestApiResponse[models.AdjustCrossMarginMaxLeverageResponse], error) {
	localVarHTTPMethod := http.MethodPost
	localVarPath := a.client.cfg.BasePath + "/sapi/v1/margin/max-leverage"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.maxLeverage == nil {
		return nil, common.ReportError("maxLeverage is required and must be specified")
	}

	common.ParameterAddToHeaderOrQuery(localVarQueryParams, "maxLeverage", r.maxLeverage, "form", "")

	resp, err := SendRequest[models.AdjustCrossMarginMaxLeverageResponse](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}

type ApiDisableIsolatedMarginAccountRequest struct {
	ctx        context.Context
	ApiService *AccountAPIService
	symbol     *string
	recvWindow *int64
}

func (r ApiDisableIsolatedMarginAccountRequest) Symbol(symbol string) ApiDisableIsolatedMarginAccountRequest {
	r.symbol = &symbol
	return r
}

func (r ApiDisableIsolatedMarginAccountRequest) RecvWindow(recvWindow int64) ApiDisableIsolatedMarginAccountRequest {
	r.recvWindow = &recvWindow
	return r
}

func (r ApiDisableIsolatedMarginAccountRequest) Execute() (*common.RestApiResponse[models.DisableIsolatedMarginAccountResponse], error) {
	return r.ApiService.DisableIsolatedMarginAccountExecute(r)
}

/*
DisableIsolatedMarginAccount Disable Isolated Margin Account (TRADE)
Delete /sapi/v1/margin/isolated/account

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#disable-isolated-margin-account

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param symbol -
@param recvWindow -
@return ApiDisableIsolatedMarginAccountRequest
*/
func (a *AccountAPIService) DisableIsolatedMarginAccount(ctx context.Context) ApiDisableIsolatedMarginAccountRequest {
	return ApiDisableIsolatedMarginAccountRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return DisableIsolatedMarginAccountResponse
func (a *AccountAPIService) DisableIsolatedMarginAccountExecute(r ApiDisableIsolatedMarginAccountRequest) (*common.RestApiResponse[models.DisableIsolatedMarginAccountResponse], error) {
	localVarHTTPMethod := http.MethodDelete
	localVarPath := a.client.cfg.BasePath + "/sapi/v1/margin/isolated/account"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.symbol == nil {
		return nil, common.ReportError("symbol is required and must be specified")
	}

	common.ParameterAddToHeaderOrQuery(localVarQueryParams, "symbol", r.symbol, "form", "")
	if r.recvWindow != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "recvWindow", r.recvWindow, "form", "")
	}

	resp, err := SendRequest[models.DisableIsolatedMarginAccountResponse](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}

type ApiEnableIsolatedMarginAccountRequest struct {
	ctx        context.Context
	ApiService *AccountAPIService
	symbol     *string
	recvWindow *int64
}

func (r ApiEnableIsolatedMarginAccountRequest) Symbol(symbol string) ApiEnableIsolatedMarginAccountRequest {
	r.symbol = &symbol
	return r
}

func (r ApiEnableIsolatedMarginAccountRequest) RecvWindow(recvWindow int64) ApiEnableIsolatedMarginAccountRequest {
	r.recvWindow = &recvWindow
	return r
}

func (r ApiEnableIsolatedMarginAccountRequest) Execute() (*common.RestApiResponse[models.EnableIsolatedMarginAccountResponse], error) {
	return r.ApiService.EnableIsolatedMarginAccountExecute(r)
}

/*
EnableIsolatedMarginAccount Enable Isolated Margin Account (TRADE)
Post /sapi/v1/margin/isolated/account

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#enable-isolated-margin-account

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param symbol -
@param recvWindow -
@return ApiEnableIsolatedMarginAccountRequest
*/
func (a *AccountAPIService) EnableIsolatedMarginAccount(ctx context.Context) ApiEnableIsolatedMarginAccountRequest {
	return ApiEnableIsolatedMarginAccountRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return EnableIsolatedMarginAccountResponse
func (a *AccountAPIService) EnableIsolatedMarginAccountExecute(r ApiEnableIsolatedMarginAccountRequest) (*common.RestApiResponse[models.EnableIsolatedMarginAccountResponse], error) {
	localVarHTTPMethod := http.MethodPost
	localVarPath := a.client.cfg.BasePath + "/sapi/v1/margin/isolated/account"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.symbol == nil {
		return nil, common.ReportError("symbol is required and must be specified")
	}

	common.ParameterAddToHeaderOrQuery(localVarQueryParams, "symbol", r.symbol, "form", "")
	if r.recvWindow != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "recvWindow", r.recvWindow, "form", "")
	}

	resp, err := SendRequest[models.EnableIsolatedMarginAccountResponse](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}

type ApiGetBnbBurnStatusRequest struct {
	ctx        context.Context
	ApiService *AccountAPIService
	recvWindow *int64
}

func (r ApiGetBnbBurnStatusRequest) RecvWindow(recvWindow int64) ApiGetBnbBurnStatusRequest {
	r.recvWindow = &recvWindow
	return r
}

func (r ApiGetBnbBurnStatusRequest) Execute() (*common.RestApiResponse[models.GetBnbBurnStatusResponse], error) {
	return r.ApiService.GetBnbBurnStatusExecute(r)
}

/*
GetBnbBurnStatus Get BNB Burn Status (USER_DATA)
Get /sapi/v1/bnbBurn

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#get-bnb-burn-status

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param recvWindow -
@return ApiGetBnbBurnStatusRequest
*/
func (a *AccountAPIService) GetBnbBurnStatus(ctx context.Context) ApiGetBnbBurnStatusRequest {
	return ApiGetBnbBurnStatusRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return GetBnbBurnStatusResponse
func (a *AccountAPIService) GetBnbBurnStatusExecute(r ApiGetBnbBurnStatusRequest) (*common.RestApiResponse[models.GetBnbBurnStatusResponse], error) {
	localVarHTTPMethod := http.MethodGet
	localVarPath := a.client.cfg.BasePath + "/sapi/v1/bnbBurn"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.recvWindow != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "recvWindow", r.recvWindow, "form", "")
	}

	resp, err := SendRequest[models.GetBnbBurnStatusResponse](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}

type ApiGetSummaryOfMarginAccountRequest struct {
	ctx        context.Context
	ApiService *AccountAPIService
	recvWindow *int64
}

func (r ApiGetSummaryOfMarginAccountRequest) RecvWindow(recvWindow int64) ApiGetSummaryOfMarginAccountRequest {
	r.recvWindow = &recvWindow
	return r
}

func (r ApiGetSummaryOfMarginAccountRequest) Execute() (*common.RestApiResponse[models.GetSummaryOfMarginAccountResponse], error) {
	return r.ApiService.GetSummaryOfMarginAccountExecute(r)
}

/*
GetSummaryOfMarginAccount Get Summary of Margin account (USER_DATA)
Get /sapi/v1/margin/tradeCoeff

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#get-summary-of-margin-account

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param recvWindow -
@return ApiGetSummaryOfMarginAccountRequest
*/
func (a *AccountAPIService) GetSummaryOfMarginAccount(ctx context.Context) ApiGetSummaryOfMarginAccountRequest {
	return ApiGetSummaryOfMarginAccountRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return GetSummaryOfMarginAccountResponse
func (a *AccountAPIService) GetSummaryOfMarginAccountExecute(r ApiGetSummaryOfMarginAccountRequest) (*common.RestApiResponse[models.GetSummaryOfMarginAccountResponse], error) {
	localVarHTTPMethod := http.MethodGet
	localVarPath := a.client.cfg.BasePath + "/sapi/v1/margin/tradeCoeff"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.recvWindow != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "recvWindow", r.recvWindow, "form", "")
	}

	resp, err := SendRequest[models.GetSummaryOfMarginAccountResponse](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}

type ApiQueryCrossIsolatedMarginCapitalFlowRequest struct {
	ctx        context.Context
	ApiService *AccountAPIService
	asset      *string
	symbol     *string
	type_      *models.QueryCrossIsolatedMarginCapitalFlowTypeParameter
	startTime  *int64
	endTime    *int64
	fromId     *int64
	limit      *int64
	recvWindow *int64
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowRequest) Asset(asset string) ApiQueryCrossIsolatedMarginCapitalFlowRequest {
	r.asset = &asset
	return r
}

// Mandatory for Isolated data
func (r ApiQueryCrossIsolatedMarginCapitalFlowRequest) Symbol(symbol string) ApiQueryCrossIsolatedMarginCapitalFlowRequest {
	r.symbol = &symbol
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowRequest) Type(type_ models.QueryCrossIsolatedMarginCapitalFlowTypeParameter) ApiQueryCrossIsolatedMarginCapitalFlowRequest {
	r.type_ = &type_
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowRequest) StartTime(startTime int64) ApiQueryCrossIsolatedMarginCapitalFlowRequest {
	r.startTime = &startTime
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowRequest) EndTime(endTime int64) ApiQueryCrossIsolatedMarginCapitalFlowRequest {
	r.endTime = &endTime
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowRequest) FromId(fromId int64) ApiQueryCrossIsolatedMarginCapitalFlowRequest {
	r.fromId = &fromId
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowRequest) Limit(limit int64) ApiQueryCrossIsolatedMarginCapitalFlowRequest {
	r.limit = &limit
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowRequest) RecvWindow(recvWindow int64) ApiQueryCrossIsolatedMarginCapitalFlowRequest {
	r.recvWindow = &recvWindow
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowRequest) Execute() (*common.RestApiResponse[models.QueryCrossIsolatedMarginCapitalFlowResponse], error) {
	return r.ApiService.QueryCrossIsolatedMarginCapitalFlowExecute(r)
}

/*
QueryCrossIsolatedMarginCapitalFlow Query Cross Isolated Margin Capital Flow (USER_DATA)
Get /sapi/v1/margin/capital-flow

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#query-cross-isolated-margin-capital-flow

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param asset -
@param symbol -  Mandatory for Isolated data
@param type_ -
@param startTime -
@param endTime -
@param fromId -
@param limit -
@param recvWindow -
@return ApiQueryCrossIsolatedMarginCapitalFlowRequest
*/
func (a *AccountAPIService) QueryCrossIsolatedMarginCapitalFlow(ctx context.Context) ApiQueryCrossIsolatedMarginCapitalFlowRequest {
	return ApiQueryCrossIsolatedMarginCapitalFlowRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return QueryCrossIsolatedMarginCapitalFlowResponse
func (a *AccountAPIService) QueryCrossIsolatedMarginCapitalFlowExecute(r ApiQueryCrossIsolatedMarginCapitalFlowRequest) (*common.RestApiResponse[models.QueryCrossIsolatedMarginCapitalFlowResponse], error) {
	localVarHTTPMethod := http.MethodGet
	localVarPath := a.client.cfg.BasePath + "/sapi/v1/margin/capital-flow"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.asset != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "asset", r.asset, "form", "")
	}
	if r.symbol != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "symbol", r.symbol, "form", "")
	}
	if r.type_ != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "type", r.type_, "form", "")
	}
	if r.startTime != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "startTime", r.startTime, "form", "")
	}
	if r.endTime != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "endTime", r.endTime, "form", "")
	}
	if r.fromId != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "fromId", r.fromId, "form", "")
	}
	if r.limit != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "limit", r.limit, "form", "")
	}
	if r.recvWindow != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "recvWindow", r.recvWindow, "form", "")
	}

	resp, err := SendRequest[models.QueryCrossIsolatedMarginCapitalFlowResponse](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}

type ApiQueryCrossIsolatedMarginCapitalFlowV2Request struct {
	ctx        context.Context
	ApiService *AccountAPIService
	asset      *string
	symbol     *string
	type_      *models.QueryCrossIsolatedMarginCapitalFlowTypeParameter
	startTime  *int64
	endTime    *int64
	fromId     *int64
	limit      *int64
	recvWindow *int64
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowV2Request) Asset(asset string) ApiQueryCrossIsolatedMarginCapitalFlowV2Request {
	r.asset = &asset
	return r
}

// Mandatory for Isolated data
func (r ApiQueryCrossIsolatedMarginCapitalFlowV2Request) Symbol(symbol string) ApiQueryCrossIsolatedMarginCapitalFlowV2Request {
	r.symbol = &symbol
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowV2Request) Type(type_ models.QueryCrossIsolatedMarginCapitalFlowTypeParameter) ApiQueryCrossIsolatedMarginCapitalFlowV2Request {
	r.type_ = &type_
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowV2Request) StartTime(startTime int64) ApiQueryCrossIsolatedMarginCapitalFlowV2Request {
	r.startTime = &startTime
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowV2Request) EndTime(endTime int64) ApiQueryCrossIsolatedMarginCapitalFlowV2Request {
	r.endTime = &endTime
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowV2Request) FromId(fromId int64) ApiQueryCrossIsolatedMarginCapitalFlowV2Request {
	r.fromId = &fromId
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowV2Request) Limit(limit int64) ApiQueryCrossIsolatedMarginCapitalFlowV2Request {
	r.limit = &limit
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowV2Request) RecvWindow(recvWindow int64) ApiQueryCrossIsolatedMarginCapitalFlowV2Request {
	r.recvWindow = &recvWindow
	return r
}

func (r ApiQueryCrossIsolatedMarginCapitalFlowV2Request) Execute() (*common.RestApiResponse[models.QueryCrossIsolatedMarginCapitalFlowV2Response], error) {
	return r.ApiService.QueryCrossIsolatedMarginCapitalFlowV2Execute(r)
}

/*
QueryCrossIsolatedMarginCapitalFlowV2 Query Cross Isolated Margin Capital Flow V2 (USER_DATA)
Get /sapi/v2/margin/capital-flow

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#query-cross-isolated-margin-capital-flow-v2

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param asset -
@param symbol -  Mandatory for Isolated data
@param type_ -
@param startTime -
@param endTime -
@param fromId -
@param limit -
@param recvWindow -
@return ApiQueryCrossIsolatedMarginCapitalFlowV2Request
*/
func (a *AccountAPIService) QueryCrossIsolatedMarginCapitalFlowV2(ctx context.Context) ApiQueryCrossIsolatedMarginCapitalFlowV2Request {
	return ApiQueryCrossIsolatedMarginCapitalFlowV2Request{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return QueryCrossIsolatedMarginCapitalFlowV2Response
func (a *AccountAPIService) QueryCrossIsolatedMarginCapitalFlowV2Execute(r ApiQueryCrossIsolatedMarginCapitalFlowV2Request) (*common.RestApiResponse[models.QueryCrossIsolatedMarginCapitalFlowV2Response], error) {
	localVarHTTPMethod := http.MethodGet
	localVarPath := a.client.cfg.BasePath + "/sapi/v2/margin/capital-flow"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.asset != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "asset", r.asset, "form", "")
	}
	if r.symbol != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "symbol", r.symbol, "form", "")
	}
	if r.type_ != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "type", r.type_, "form", "")
	}
	if r.startTime != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "startTime", r.startTime, "form", "")
	}
	if r.endTime != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "endTime", r.endTime, "form", "")
	}
	if r.fromId != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "fromId", r.fromId, "form", "")
	}
	if r.limit != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "limit", r.limit, "form", "")
	}
	if r.recvWindow != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "recvWindow", r.recvWindow, "form", "")
	}

	resp, err := SendRequest[models.QueryCrossIsolatedMarginCapitalFlowV2Response](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}

type ApiQueryCrossMarginAccountDetailsRequest struct {
	ctx        context.Context
	ApiService *AccountAPIService
	recvWindow *int64
}

func (r ApiQueryCrossMarginAccountDetailsRequest) RecvWindow(recvWindow int64) ApiQueryCrossMarginAccountDetailsRequest {
	r.recvWindow = &recvWindow
	return r
}

func (r ApiQueryCrossMarginAccountDetailsRequest) Execute() (*common.RestApiResponse[models.QueryCrossMarginAccountDetailsResponse], error) {
	return r.ApiService.QueryCrossMarginAccountDetailsExecute(r)
}

/*
QueryCrossMarginAccountDetails Query Cross Margin Account Details (USER_DATA)
Get /sapi/v1/margin/account

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#query-cross-margin-account-details

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param recvWindow -
@return ApiQueryCrossMarginAccountDetailsRequest
*/
func (a *AccountAPIService) QueryCrossMarginAccountDetails(ctx context.Context) ApiQueryCrossMarginAccountDetailsRequest {
	return ApiQueryCrossMarginAccountDetailsRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return QueryCrossMarginAccountDetailsResponse
func (a *AccountAPIService) QueryCrossMarginAccountDetailsExecute(r ApiQueryCrossMarginAccountDetailsRequest) (*common.RestApiResponse[models.QueryCrossMarginAccountDetailsResponse], error) {
	localVarHTTPMethod := http.MethodGet
	localVarPath := a.client.cfg.BasePath + "/sapi/v1/margin/account"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.recvWindow != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "recvWindow", r.recvWindow, "form", "")
	}

	resp, err := SendRequest[models.QueryCrossMarginAccountDetailsResponse](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}

type ApiQueryCrossMarginFeeDataRequest struct {
	ctx        context.Context
	ApiService *AccountAPIService
	vipLevel   *int64
	coin       *string
	recvWindow *int64
}

// User&#39;s current specific margin data will be returned if vipLevel is omitted
func (r ApiQueryCrossMarginFeeDataRequest) VipLevel(vipLevel int64) ApiQueryCrossMarginFeeDataRequest {
	r.vipLevel = &vipLevel
	return r
}

func (r ApiQueryCrossMarginFeeDataRequest) Coin(coin string) ApiQueryCrossMarginFeeDataRequest {
	r.coin = &coin
	return r
}

func (r ApiQueryCrossMarginFeeDataRequest) RecvWindow(recvWindow int64) ApiQueryCrossMarginFeeDataRequest {
	r.recvWindow = &recvWindow
	return r
}

func (r ApiQueryCrossMarginFeeDataRequest) Execute() (*common.RestApiResponse[models.QueryCrossMarginFeeDataResponse], error) {
	return r.ApiService.QueryCrossMarginFeeDataExecute(r)
}

/*
QueryCrossMarginFeeData Query Cross Margin Fee Data (USER_DATA)
Get /sapi/v1/margin/crossMarginData

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#query-cross-margin-fee-data

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param vipLevel -  User's current specific margin data will be returned if vipLevel is omitted
@param coin -
@param recvWindow -
@return ApiQueryCrossMarginFeeDataRequest
*/
func (a *AccountAPIService) QueryCrossMarginFeeData(ctx context.Context) ApiQueryCrossMarginFeeDataRequest {
	return ApiQueryCrossMarginFeeDataRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return QueryCrossMarginFeeDataResponse
func (a *AccountAPIService) QueryCrossMarginFeeDataExecute(r ApiQueryCrossMarginFeeDataRequest) (*common.RestApiResponse[models.QueryCrossMarginFeeDataResponse], error) {
	localVarHTTPMethod := http.MethodGet
	localVarPath := a.client.cfg.BasePath + "/sapi/v1/margin/crossMarginData"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.vipLevel != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "vipLevel", r.vipLevel, "form", "")
	}
	if r.coin != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "coin", r.coin, "form", "")
	}
	if r.recvWindow != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "recvWindow", r.recvWindow, "form", "")
	}

	resp, err := SendRequest[models.QueryCrossMarginFeeDataResponse](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}

type ApiQueryEnabledIsolatedMarginAccountLimitRequest struct {
	ctx        context.Context
	ApiService *AccountAPIService
	recvWindow *int64
}

func (r ApiQueryEnabledIsolatedMarginAccountLimitRequest) RecvWindow(recvWindow int64) ApiQueryEnabledIsolatedMarginAccountLimitRequest {
	r.recvWindow = &recvWindow
	return r
}

func (r ApiQueryEnabledIsolatedMarginAccountLimitRequest) Execute() (*common.RestApiResponse[models.QueryEnabledIsolatedMarginAccountLimitResponse], error) {
	return r.ApiService.QueryEnabledIsolatedMarginAccountLimitExecute(r)
}

/*
QueryEnabledIsolatedMarginAccountLimit Query Enabled Isolated Margin Account Limit (USER_DATA)
Get /sapi/v1/margin/isolated/accountLimit

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#query-enabled-isolated-margin-account-limit

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param recvWindow -
@return ApiQueryEnabledIsolatedMarginAccountLimitRequest
*/
func (a *AccountAPIService) QueryEnabledIsolatedMarginAccountLimit(ctx context.Context) ApiQueryEnabledIsolatedMarginAccountLimitRequest {
	return ApiQueryEnabledIsolatedMarginAccountLimitRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return QueryEnabledIsolatedMarginAccountLimitResponse
func (a *AccountAPIService) QueryEnabledIsolatedMarginAccountLimitExecute(r ApiQueryEnabledIsolatedMarginAccountLimitRequest) (*common.RestApiResponse[models.QueryEnabledIsolatedMarginAccountLimitResponse], error) {
	localVarHTTPMethod := http.MethodGet
	localVarPath := a.client.cfg.BasePath + "/sapi/v1/margin/isolated/accountLimit"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.recvWindow != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "recvWindow", r.recvWindow, "form", "")
	}

	resp, err := SendRequest[models.QueryEnabledIsolatedMarginAccountLimitResponse](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}

type ApiQueryIsolatedMarginAccountInfoRequest struct {
	ctx        context.Context
	ApiService *AccountAPIService
	symbols    *string
	recvWindow *int64
}

func (r ApiQueryIsolatedMarginAccountInfoRequest) Symbols(symbols string) ApiQueryIsolatedMarginAccountInfoRequest {
	r.symbols = &symbols
	return r
}

func (r ApiQueryIsolatedMarginAccountInfoRequest) RecvWindow(recvWindow int64) ApiQueryIsolatedMarginAccountInfoRequest {
	r.recvWindow = &recvWindow
	return r
}

func (r ApiQueryIsolatedMarginAccountInfoRequest) Execute() (*common.RestApiResponse[models.QueryIsolatedMarginAccountInfoResponse], error) {
	return r.ApiService.QueryIsolatedMarginAccountInfoExecute(r)
}

/*
QueryIsolatedMarginAccountInfo Query Isolated Margin Account Info (USER_DATA)
Get /sapi/v1/margin/isolated/account

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#query-isolated-margin-account-info

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param symbols -
@param recvWindow -
@return ApiQueryIsolatedMarginAccountInfoRequest
*/
func (a *AccountAPIService) QueryIsolatedMarginAccountInfo(ctx context.Context) ApiQueryIsolatedMarginAccountInfoRequest {
	return ApiQueryIsolatedMarginAccountInfoRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return QueryIsolatedMarginAccountInfoResponse
func (a *AccountAPIService) QueryIsolatedMarginAccountInfoExecute(r ApiQueryIsolatedMarginAccountInfoRequest) (*common.RestApiResponse[models.QueryIsolatedMarginAccountInfoResponse], error) {
	localVarHTTPMethod := http.MethodGet
	localVarPath := a.client.cfg.BasePath + "/sapi/v1/margin/isolated/account"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.symbols != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "symbols", r.symbols, "form", "")
	}
	if r.recvWindow != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "recvWindow", r.recvWindow, "form", "")
	}

	resp, err := SendRequest[models.QueryIsolatedMarginAccountInfoResponse](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}

type ApiQueryIsolatedMarginFeeDataRequest struct {
	ctx        context.Context
	ApiService *AccountAPIService
	vipLevel   *int64
	symbol     *string
	recvWindow *int64
}

func (r ApiQueryIsolatedMarginFeeDataRequest) VipLevel(vipLevel int64) ApiQueryIsolatedMarginFeeDataRequest {
	r.vipLevel = &vipLevel
	return r
}

func (r ApiQueryIsolatedMarginFeeDataRequest) Symbol(symbol string) ApiQueryIsolatedMarginFeeDataRequest {
	r.symbol = &symbol
	return r
}

func (r ApiQueryIsolatedMarginFeeDataRequest) RecvWindow(recvWindow int64) ApiQueryIsolatedMarginFeeDataRequest {
	r.recvWindow = &recvWindow
	return r
}

func (r ApiQueryIsolatedMarginFeeDataRequest) Execute() (*common.RestApiResponse[models.QueryIsolatedMarginFeeDataResponse], error) {
	return r.ApiService.QueryIsolatedMarginFeeDataExecute(r)
}

/*
QueryIsolatedMarginFeeData Query Isolated Margin Fee Data (USER_DATA)
Get /sapi/v1/margin/isolatedMarginData

https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/account#query-isolated-margin-fee-data

@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
@param vipLevel -
@param symbol -
@param recvWindow -
@return ApiQueryIsolatedMarginFeeDataRequest
*/
func (a *AccountAPIService) QueryIsolatedMarginFeeData(ctx context.Context) ApiQueryIsolatedMarginFeeDataRequest {
	return ApiQueryIsolatedMarginFeeDataRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// Execute executes the request
//
//	@return QueryIsolatedMarginFeeDataResponse
func (a *AccountAPIService) QueryIsolatedMarginFeeDataExecute(r ApiQueryIsolatedMarginFeeDataRequest) (*common.RestApiResponse[models.QueryIsolatedMarginFeeDataResponse], error) {
	localVarHTTPMethod := http.MethodGet
	localVarPath := a.client.cfg.BasePath + "/sapi/v1/margin/isolatedMarginData"

	localVarQueryParams := url.Values{}
	localVarBodyParameters := make(map[string]interface{})

	if r.vipLevel != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "vipLevel", r.vipLevel, "form", "")
	}
	if r.symbol != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "symbol", r.symbol, "form", "")
	}
	if r.recvWindow != nil {
		common.ParameterAddToHeaderOrQuery(localVarQueryParams, "recvWindow", r.recvWindow, "form", "")
	}

	resp, err := SendRequest[models.QueryIsolatedMarginFeeDataResponse](
		r.ctx,
		localVarPath,
		localVarHTTPMethod,
		localVarQueryParams,
		localVarBodyParameters,
		a.client.cfg,
		true,
	)
	if err != nil || resp == nil {
		return nil, err
	}

	return resp, nil
}
