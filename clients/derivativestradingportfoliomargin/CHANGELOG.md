### Changelog

## 1.25.0 - 2026-11-30

### Added (6)

#### REST API

- `cancelAllCmAlgoOpenOrders()` (`DELETE /papi/v1/cm/algo/allOpenOrders`)
- `cancelCmAlgoOrder()` (`DELETE /papi/v1/cm/algo/order`)
- `newCmAlgoOrder()` (`POST /papi/v1/cm/algo/order`)
- `queryAllCurrentCmOpenAlgoOrders()` (`GET /papi/v1/cm/algo/openAlgoOrders`)
- `queryCmAlgoOrderHistory()` (`GET /papi/v1/cm/algo/allAlgoOrders`)
- `queryCurrentCmOpenAlgoOrder()` (`GET /papi/v1/cm/algo/algoOrder`)

### Changed (6)

#### REST API

- Added response schema `cancelCmAlgoOrderResponse`
- Added response schema `newCmAlgoOrderResponse`
- Added response schema `cancelAllCmAlgoOpenOrdersResponse`
- Added response schema `queryCurrentCmOpenAlgoOrderResponse`
- Added response schema `queryCmAlgoOrderHistoryResponse`
- Added response schema `queryAllCurrentCmOpenAlgoOrdersResponse`

## 1.24.0 - 2026-11-24

### Added (6)

#### REST API

- `getCmFuturesOrderDownloadLinkById()` (`GET /papi/v1/cm/order/asyn/id`)
- `getCmFuturesTradeDownloadLinkById()` (`GET /papi/v1/cm/trade/asyn/id`)
- `getCmFuturesTransactionDownloadLinkById()` (`GET /papi/v1/cm/income/asyn/id`)
- `getDownloadIdForCmFuturesOrderHistory()` (`GET /papi/v1/cm/order/asyn`)
- `getDownloadIdForCmFuturesTradeHistory()` (`GET /papi/v1/cm/trade/asyn`)
- `getDownloadIdForCmFuturesTransactionHistory()` (`GET /papi/v1/cm/income/asyn`)

### Changed (6)

#### REST API

- Added response schema `getCmFuturesTransactionDownloadLinkByIdResponse`
- Added response schema `getDownloadIdForCmFuturesOrderHistoryResponse`
- Added response schema `getDownloadIdForCmFuturesTransactionHistoryResponse`
- Added response schema `getCmFuturesTradeDownloadLinkByIdResponse`
- Added response schema `getDownloadIdForCmFuturesTradeHistoryResponse`
- Added response schema `getCmFuturesOrderDownloadLinkByIdResponse`

## 1.23.1 - 2026-11-18

### Changed (2)

#### WebSocket Streams

- Added response field `o`
  - affected events:
    - `UserDataStreamEventsResponse`
    - `openOrderLoss`
- Removed response field `O`
  - affected events:
    - `UserDataStreamEventsResponse`
    - `openOrderLoss`

## 1.23.0 - 2026-10-23

### Changed (2)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.11.0`.

#### REST API

- Modified parameter `callbackRate`:
  - description updated (max `10` → `20`)
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)

## 1.22.0 - 2026-10-22

### Changed (3)

#### REST API

- Added parameter `amount`
  - affected methods:
    - `fundCollectionByAsset()` (`POST /papi/v1/asset-collection`)
- Added parameter `futureType`
  - affected methods:
    - `fundCollectionByAsset()` (`POST /papi/v1/asset-collection`)
- Deleted parameter `page`
  - affected methods:
    - `getCmIncomeHistory()` (`GET /papi/v1/cm/income`)
    - `getUmIncomeHistory()` (`GET /papi/v1/um/income`)

## 1.21.0 - 2026-10-15

### Changed (5)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.10.0`.
- Updated dependencies.
- Raised the minimum Go version to `1.26`.

#### REST API

- Added parameter `amount`
  - affected methods:
    - `fundCollectionByAsset()` (`POST /papi/v1/asset-collection`)
- Added parameter `futureType`
  - affected methods:
    - `fundCollectionByAsset()` (`POST /papi/v1/asset-collection`)

## 1.20.1 - 2026-10-14

### Changed (1)

#### REST API

- Modified parameter `leverage`:
  - description updated
  - maximum removed: `125`
  - affected methods:
    - `changeUmInitialLeverage()` (`POST /papi/v1/um/leverage`)

## 1.20.0 - 2026-10-01

### Changed (3)

#### REST API

- Modified parameter `selfTradePreventionMode`:
  - enum removed: `NONE`
  - affected methods:
    - `newUmOrder()` (`POST /papi/v1/um/order`)
#### WebSocket Streams

- Modified response schema `UserDataStreamEventsResponse`:
  - oneOf modified

## 1.19.1 - 2026-10-01

### Changed (1)

- Fixed `oneOf` response deserialization: when a response matches more than one schema, the first matching schema is now kept instead of returning an error.

## 1.19.0 - 2026-09-28

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.9.0`.

## 1.18.2 - 2026-09-28

### Changed (1)

#### REST API

- Modified parameter `incomeType`:
  - enum removed: `AUTO_EXCHANGE`
  - affected methods:
    - `getUmIncomeHistory()` (`GET /papi/v1/um/income`)

## 1.18.1 - 2026-09-25

### Changed (3)

#### REST API

- Modified response for `accountBalance()` (`GET /papi/v1/balance`):
  - oneOf modified

- Modified response schema `accountBalanceResponse`:
  - oneOf modified

## 1.18.0 - 2026-09-14

### Changed (7)

#### REST API

- Removed response schema `newUmConditionalOrderResponse`
- Removed response schema `queryAllUmConditionalOrdersResponse`
- Removed response schema `cancelAllUmOpenConditionalOrdersResponse`
- Removed response schema `cancelUmConditionalOrderResponse`
- Removed response schema `queryCurrentUmOpenConditionalOrderResponse`
- Removed response schema `queryAllCurrentUmOpenConditionalOrdersResponse`
- Removed response schema `queryUmConditionalOrderHistoryResponse`

### Removed (7)

#### REST API

- `cancelAllUmOpenConditionalOrders()` (`DELETE /papi/v1/um/conditional/allOpenOrders`)
- `cancelUmConditionalOrder()` (`DELETE /papi/v1/um/conditional/order`)
- `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
- `queryAllCurrentUmOpenConditionalOrders()` (`GET /papi/v1/um/conditional/openOrders`)
- `queryAllUmConditionalOrders()` (`GET /papi/v1/um/conditional/allOrders`)
- `queryCurrentUmOpenConditionalOrder()` (`GET /papi/v1/um/conditional/openOrder`)
- `queryUmConditionalOrderHistory()` (`GET /papi/v1/um/conditional/orderHistory`)

## 1.17.1 - 2026-09-09

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.8.1`.

## 1.17.0 - 2026-09-02

### Changed (17)

#### REST API

- Modified parameter `activatePrice`:
  - type `float32` → `float64`
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- Modified parameter `activationPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `newCmConditionalOrder()` (`POST /papi/v1/cm/conditional/order`)
    - `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
- Modified parameter `amount`:
  - type `float32` → `float64`
  - affected methods:
    - `bnbTransfer()` (`POST /papi/v1/bnb-transfer`)
    - `marginAccountBorrow()` (`POST /papi/v1/marginLoan`)
    - `marginAccountRepay()` (`POST /papi/v1/repayLoan`)
- Modified parameter `callbackRate`:
  - type `float32` → `float64`
  - affected methods:
    - `newCmConditionalOrder()` (`POST /papi/v1/cm/conditional/order`)
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
    - `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
- Modified parameter `icebergQty`:
  - type `float32` → `float64`
  - affected methods:
    - `newMarginOrder()` (`POST /papi/v1/margin/order`)
- Modified parameter `limitIcebergQty`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /papi/v1/margin/order/oco`)
- Modified parameter `price`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /papi/v1/margin/order/oco`)
    - `modifyCmOrder()` (`PUT /papi/v1/cm/order`)
    - `modifyUmOrder()` (`PUT /papi/v1/um/order`)
    - `newCmConditionalOrder()` (`POST /papi/v1/cm/conditional/order`)
    - `newCmOrder()` (`POST /papi/v1/cm/order`)
    - `newMarginOrder()` (`POST /papi/v1/margin/order`)
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
    - `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
    - `newUmOrder()` (`POST /papi/v1/um/order`)
- Modified parameter `quantity`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /papi/v1/margin/order/oco`)
    - `modifyCmOrder()` (`PUT /papi/v1/cm/order`)
    - `modifyUmOrder()` (`PUT /papi/v1/um/order`)
    - `newCmConditionalOrder()` (`POST /papi/v1/cm/conditional/order`)
    - `newCmOrder()` (`POST /papi/v1/cm/order`)
    - `newMarginOrder()` (`POST /papi/v1/margin/order`)
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
    - `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
    - `newUmOrder()` (`POST /papi/v1/um/order`)
- Modified parameter `quoteOrderQty`:
  - type `float32` → `float64`
  - affected methods:
    - `newMarginOrder()` (`POST /papi/v1/margin/order`)
- Modified parameter `stopIcebergQty`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /papi/v1/margin/order/oco`)
- Modified parameter `stopLimitPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /papi/v1/margin/order/oco`)
- Modified parameter `stopPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /papi/v1/margin/order/oco`)
    - `newCmConditionalOrder()` (`POST /papi/v1/cm/conditional/order`)
    - `newMarginOrder()` (`POST /papi/v1/margin/order`)
    - `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
- Modified parameter `triggerPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- Modified response for `cmNotionalAndLeverageBrackets()` (`GET /papi/v1/cm/leverageBracket`):
  - items.`brackets`.items.`cum`: type `float32` → `float64`
  - items.`brackets`.items.`maintMarginRatio`: type `float32` → `float64`
- Modified response for `portfolioMarginUmTradingQuantitativeRulesIndicators()` (`GET /papi/v1/um/apiTradingStatus`):
  - `indicators`.`BTCUSDT`.items.`triggerValue`: type `float32` → `float64`
  - `indicators`.`BTCUSDT`.items.`value`: type `float32` → `float64`
- Modified response for `queryUserNegativeBalanceAutoExchangeRecord()` (`GET /papi/v1/portfolio/negative-balance-exchange-record`):
  - `rows`.items.`details`.items.`negativeBalance`: type `float32` → `float64`
- Modified response for `umNotionalAndLeverageBrackets()` (`GET /papi/v1/um/leverageBracket`):
  - items.`brackets`.items.`maintMarginRatio`: type `float32` → `float64`

## 1.16.0 - 2026-08-28

### Changed (2)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.8.0`.
- Updated dependencies.

## 1.15.0 - 2026-08-25

### Changed (4)

#### REST API

- Added parameter `closePosition`
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- Modified parameter `quantity`:
  - required: `true` → `false`
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- Modified response for `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`):
  - property `closePosition` added

- Added response field `closePosition`
  - affected events:
    - `newUmAlgoOrderResponse`

## 1.14.1 - 2026-08-24

### Changed (7)

#### REST API

- Marked `cancelAllUmOpenConditionalOrders()` (`DELETE /papi/v1/um/conditional/allOpenOrders`) as deprecated.
- Marked `cancelUmConditionalOrder()` (`DELETE /papi/v1/um/conditional/order`) as deprecated.
- Marked `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`) as deprecated.
- Marked `queryAllCurrentUmOpenConditionalOrders()` (`GET /papi/v1/um/conditional/openOrders`) as deprecated.
- Marked `queryAllUmConditionalOrders()` (`GET /papi/v1/um/conditional/allOrders`) as deprecated.
- Marked `queryCurrentUmOpenConditionalOrder()` (`GET /papi/v1/um/conditional/openOrder`) as deprecated.
- Marked `queryUmConditionalOrderHistory()` (`GET /papi/v1/um/conditional/orderHistory`) as deprecated.

## 1.14.0 - 2026-08-19

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.7.0`.

## 1.13.0 - 2026-08-14

### Changed (2)

#### WebSocket Streams

- Modified response field `a`:
  - property `S` added
  - affected events:
    - `UserDataStreamEventsResponse`
    - `accountUpdate`
- Modified response field `ao`:
  - property `ia` added
  - affected events:
    - `UserDataStreamEventsResponse`
    - `algoOrderUpdate`

## 1.12.0 - 2026-08-06

### Changed (2)

#### REST API

- Modified response for `modifyCmOrder()` (`PUT /papi/v1/cm/order`):
  - property `cumBase` deleted
  - property `avgPrice` deleted

- Modified response for `modifyUmOrder()` (`PUT /papi/v1/um/order`):
  - property `avgPrice` deleted
  - property `cumQuote` deleted

## 1.11.0 - 2026-07-28

### Changed (5)

#### REST API

- Added parameter `modifyId`
  - affected methods:
    - `modifyCmOrder()` (`PUT /papi/v1/cm/order`)
    - `modifyUmOrder()` (`PUT /papi/v1/um/order`)
- Modified response for `modifyCmOrder()` (`PUT /papi/v1/cm/order`):
  - property `modifyId` added

- Modified response for `queryCmModifyOrderHistory()` (`GET /papi/v1/cm/orderAmendment`):
  - items.`amendment`: property `modifyId` added
  - items.`amendment`: property `modifyId` added

- Modified response for `modifyUmOrder()` (`PUT /papi/v1/um/order`):
  - property `modifyId` added

- Modified response for `queryUmModifyOrderHistory()` (`GET /papi/v1/um/orderAmendment`):
  - items.`amendment`: property `modifyId` added
  - items.`amendment`: property `modifyId` added

## 1.10.0 - 2026-07-15

### Changed (5)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.6.0`.

#### REST API

- Modified response for `cancelCmOrder()` (`DELETE /papi/v1/cm/order`):
  - property `avgPrice` deleted
  - property `cumBase` deleted

- Modified response for `newCmOrder()` (`POST /papi/v1/cm/order`):
  - property `avgPrice` deleted
  - property `cumBase` deleted

- Modified response for `cancelUmOrder()` (`DELETE /papi/v1/um/order`):
  - property `cumQuote` deleted
  - property `avgPrice` deleted

- Modified response for `newUmOrder()` (`POST /papi/v1/um/order`):
  - property `cumQuote` deleted
  - property `avgPrice` deleted

## 1.9.0 - 2026-07-14

### Changed (31)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.4.0`.

#### REST API

- Modified parameter `algoType`:
  - enum added: `CONDITIONAL`
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- Modified parameter `archived`:
  - enum added: `true`, `false`
  - affected methods:
    - `getMarginBorrowLoanInterestHistory()` (`GET /papi/v1/margin/marginInterestHistory`)
    - `queryMarginLoanRecord()` (`GET /papi/v1/margin/marginLoan`)
    - `queryMarginRepayRecord()` (`GET /papi/v1/margin/repayLoan`)
- Modified parameter `autoRepay`:
  - enum added: `true`, `false`
  - affected methods:
    - `changeAutoRepayFuturesStatus()` (`POST /papi/v1/repay-futures-switch`)
- Modified parameter `autoRepayAtCancel`:
  - enum added: `true`, `false`
  - affected methods:
    - `newMarginOrder()` (`POST /papi/v1/margin/order`)
- Modified parameter `dualSidePosition`:
  - enum added: `true`, `false`
  - affected methods:
    - `changeCmPositionMode()` (`POST /papi/v1/cm/positionSide/dual`)
    - `changeUmPositionMode()` (`POST /papi/v1/um/positionSide/dual`)
- Modified parameter `feeBurn`:
  - enum added: `true`, `false`
  - affected methods:
    - `toggleBnbBurnOnUmFuturesTrade()` (`POST /papi/v1/um/feeBurn`)
- Modified parameter `incomeType`:
  - enum added: `TRANSFER`, `WELCOME_BONUS`, `FUNDING_FEE`, `REALIZED_PNL`, `COMMISSION`, `INSURANCE_CLEAR`, `DELIVERED_SETTELMENT`
  - affected methods:
    - `getCmIncomeHistory()` (`GET /papi/v1/cm/income`)
- Modified parameter `incomeType`:
  - enum added: `TRANSFER`, `WELCOME_BONUS`, `REALIZED_PNL`, `FUNDING_FEE`, `COMMISSION`, `INSURANCE_CLEAR`, `REFERRAL_KICKBACK`, `COMMISSION_REBATE`, `API_REBATE`, `CONTEST_REWARD`, `CROSS_COLLATERAL_TRANSFER`, `OPTIONS_PREMIUM_FEE`, `OPTIONS_SETTLE_PROFIT`, `INTERNAL_TRANSFER`, `AUTO_EXCHANGE`, `DELIVERED_SETTELMENT`, `COIN_SWAP_DEPOSIT`, `COIN_SWAP_WITHDRAW`, `POSITION_LIMIT_INCREASE_FEE`
  - affected methods:
    - `getUmIncomeHistory()` (`GET /papi/v1/um/income`)
- Modified parameter `newOrderRespType`:
  - enum added: `FULL`
  - affected methods:
    - `newMarginOrder()` (`POST /papi/v1/margin/order`)
- Modified parameter `priceMatch`:
  - enum removed: `NONE`
  - affected methods:
    - `newCmOrder()` (`POST /papi/v1/cm/order`)
    - `modifyCmOrder()` (`PUT /papi/v1/cm/order`)
    - `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
    - `newUmOrder()` (`POST /papi/v1/um/order`)
    - `modifyUmOrder()` (`PUT /papi/v1/um/order`)
- Modified parameter `priceMatch`:
  - enum removed: `NONE`
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- Modified parameter `priceProtect`:
  - enum added: `true`, `false`
  - affected methods:
    - `newCmConditionalOrder()` (`POST /papi/v1/cm/conditional/order`)
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
    - `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
- Modified parameter `reduceOnly`:
  - enum added: `true`, `false`
  - affected methods:
    - `newCmOrder()` (`POST /papi/v1/cm/order`)
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
    - `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
    - `newUmOrder()` (`POST /papi/v1/um/order`)
- Modified parameter `sideEffectType`:
  - enum added: `AUTO_BORROW_REPAY`
  - affected methods:
    - `newMarginOrder()` (`POST /papi/v1/margin/order`)
- Modified parameter `strategyType`:
  - enum removed: `LIMIT_MAKER`
  - affected methods:
    - `newCmConditionalOrder()` (`POST /papi/v1/cm/conditional/order`)
    - `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
- Modified parameter `symbol`:
  - required: `true` → `false`
  - affected methods:
    - `queryAllCmOrders()` (`GET /papi/v1/cm/allOrders`)
- Modified parameter `timeInForce`:
  - enum removed: `GTX`
  - affected methods:
    - `newMarginOrder()` (`POST /papi/v1/margin/order`)
- Modified parameter `timeInForce`:
  - enum added: `GTD`
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- Modified parameter `timeInForce`:
  - enum added: `GTD`
  - affected methods:
    - `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
    - `newUmOrder()` (`POST /papi/v1/um/order`)
- Modified parameter `transferSide`:
  - enum added: `TO_UM`, `FROM_UM`
  - affected methods:
    - `bnbTransfer()` (`POST /papi/v1/bnb-transfer`)
- Modified parameter `type`:
  - enum added: `STOP_LOSS`, `STOP_LOSS_LIMIT`, `TAKE_PROFIT`, `TAKE_PROFIT_LIMIT`, `LIMIT_MAKER`
  - affected methods:
    - `newMarginOrder()` (`POST /papi/v1/margin/order`)
- Modified parameter `type`:
  - enum removed: `LIMIT`, `MARKET`
  - enum added: `STOP`, `TAKE_PROFIT`, `STOP_MARKET`, `TAKE_PROFIT_MARKET`, `TRAILING_STOP_MARKET`
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- Modified parameter `workingType`:
  - enum added: `CONTRACT_PRICE`
  - affected methods:
    - `newCmConditionalOrder()` (`POST /papi/v1/cm/conditional/order`)
    - `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)
- Modified parameter `workingType`:
  - enum added: `CONTRACT_PRICE`
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- Modified response for `accountBalance()` (`GET /papi/v1/balance`):
  - oneOf modified

- Modified response for `queryCurrentUmOpenAlgoOrder()` (`GET /papi/v1/um/algo/algoOrder`):
  - property `tpPrice` deleted
  - property `tpOrderType` deleted
  - property `slPrice` deleted
  - property `slTriggerPrice` deleted
  - property `icebergQuantity` deleted
  - property `tpTriggerPrice` deleted

- Modified response for `queryUmAlgoOrderHistory()` (`GET /papi/v1/um/algo/allAlgoOrders`):
  - items: property `slPrice` deleted
  - items: property `tpOrderType` deleted
  - items: property `tpTriggerPrice` deleted
  - items: property `slTriggerPrice` deleted
  - items: property `tpPrice` deleted
  - items: property `icebergQuantity` deleted
  - items: item property `slPrice` deleted
  - items: item property `tpOrderType` deleted
  - items: item property `tpTriggerPrice` deleted
  - items: item property `slTriggerPrice` deleted
  - items: item property `tpPrice` deleted
  - items: item property `icebergQuantity` deleted

- Modified response for `queryAllCurrentUmOpenAlgoOrders()` (`GET /papi/v1/um/algo/openAlgoOrders`):
  - items: property `icebergQuantity` deleted
  - items: property `slTriggerPrice` deleted
  - items: property `tpPrice` deleted
  - items: property `actualPrice` deleted
  - items: property `tpOrderType` deleted
  - items: property `actualOrderId` deleted
  - items: property `slPrice` deleted
  - items: property `tpTriggerPrice` deleted
  - items: item property `icebergQuantity` deleted
  - items: item property `slTriggerPrice` deleted
  - items: item property `tpPrice` deleted
  - items: item property `actualPrice` deleted
  - items: item property `tpOrderType` deleted
  - items: item property `actualOrderId` deleted
  - items: item property `slPrice` deleted
  - items: item property `tpTriggerPrice` deleted

- Modified response for `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`):
  - property `icebergQuantity` deleted

- Modified response for `getUmIncomeHistory()` (`GET /papi/v1/um/income`):
  - items.`tranId`: type `integer` → `string`
  - items.`tranId`: type `integer` → `string`

## 1.8.0 - 2026-05-20

### Changed (4)

#### REST API

- Deleted parameter `closePosition`
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- Modified parameter `quantity`:
  - required: `false` → `true`
  - affected methods:
    - `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- Modified response for `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`):
  - property `closePosition` deleted
- Modified response for `cancelUmAlgoOrder()` (`DELETE /papi/v1/um/algo/order`):
  - property `complete` added
  - property `clientAlgoId` deleted
  - property `code` deleted
  - property `msg` deleted
  - property `algoId` deleted

## 1.7.0 - 2026-04-20

### Added (7)

#### REST API

- `cancelAllUmAlgoOpenOrders()` (`DELETE /papi/v1/um/algo/allOpenOrders`)
- `cancelUmAlgoOrder()` (`DELETE /papi/v1/um/algo/order`)
- `newUmAlgoOrder()` (`POST /papi/v1/um/algo/order`)
- `queryAllCurrentUmOpenAlgoOrders()` (`GET /papi/v1/um/algo/openAlgoOrders`)
- `queryCurrentUmOpenAlgoOrder()` (`GET /papi/v1/um/algo/algoOrder`)
- `queryUmAlgoOrderHistory()` (`GET /papi/v1/um/algo/allAlgoOrders`)
- `futuresTradfiPerpsContract()` (`POST /papi/v1/um/stock/contract`)

### Changed (8)

#### REST API

- Marked `cancelAllUmOpenConditionalOrders()` (`DELETE /papi/v1/um/conditional/allOpenOrders`) as deprecated.
- Marked `cancelUmConditionalOrder()` (`DELETE /papi/v1/um/conditional/order`) as deprecated.
- Marked `newUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`) as deprecated.
- Marked `queryAllCurrentUmOpenConditionalOrders()` (`GET /papi/v1/um/conditional/openOrders`) as deprecated.
- Marked `queryAllUmConditionalOrders()` (`GET /papi/v1/um/conditional/allOrders`) as deprecated.
- Marked `queryCurrentUmOpenConditionalOrder()` (`GET /papi/v1/um/conditional/openOrder`) as deprecated.
- Marked `queryUmConditionalOrderHistory()` (`GET /papi/v1/um/conditional/orderHistory`) as deprecated.
- Modified response for `getUmIncomeHistory()` (`GET /papi/v1/um/income`):
  - items.`tranId`: type `string` → `integer`
  - items.`tranId`: type `string` → `integer`

## 1.6.0 - 2026-03-26

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.2.0`.

## 1.5.0 - 2026-03-16

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.1.0`.

## 1.4.0 - 2026-02-13

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.0.0`.

## 1.3.0 - 2026-01-29

### Changed (1)

#### REST API

- Modified parameter `StrategyType`:
  - enum added: `LIMIT_MAKER`
  - affected methods:
    - `NewCmConditionalOrder()` (`POST /papi/v1/cm/conditional/order`)
    - `NewUmConditionalOrder()` (`POST /papi/v1/um/conditional/order`)

## 1.2.0 - 2026-01-23

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common` library to version `1.2.0`.

## 1.1.0 - 2026-01-13

### Changed (2)

- Updated `github.com/binance/binance-connector-go/common` library to version `1.1.0`.
- Updated directory name.

## 1.0.0 - 2025-12-17

- Initial release 
