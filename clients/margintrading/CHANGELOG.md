### Changelog

## 1.22.0 - 2026-12-11

### Changed (2)

#### REST API

- Modified response for `marginAccountNewOrder()` (`POST /sapi/v1/margin/order`):
  - `marginBuyBorrowAmount`: type `integer` → `string`

- Modified response field `marginBuyBorrowAmount`:
  - type `integer` → `string`
  - affected events:
    - `marginAccountNewOrderResponse`

## 1.21.0 - 2026-12-09

### Changed (3)

#### REST API

- Modified response for `queryCrossIsolatedMarginCapitalFlowV2()` (`GET /sapi/v2/margin/capital-flow`):
  - type `array` → `object`
  - property `nextFromId` added
  - property `rows` added

- Added response field `nextFromId`
  - affected events:
    - `queryCrossIsolatedMarginCapitalFlowV2Response`
- Added response field `rows`
  - affected events:
    - `queryCrossIsolatedMarginCapitalFlowV2Response`

## 1.20.0 - 2026-12-03

### Added (1)

#### REST API

- `queryCrossIsolatedMarginCapitalFlowV2()` (`GET /sapi/v2/margin/capital-flow`)

### Changed (1)

#### REST API

- Added response schema `queryCrossIsolatedMarginCapitalFlowV2Response`

## 1.19.0 - 2026-12-02

### Changed (1)

#### REST API

- Deleted parameter `listenKey`
  - affected methods:
    - `keepaliveUserDataStreamV2()` (`PUT /sapi/v2/margin/listen-key`)

## 1.18.0 - 2026-10-23

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.11.0`.

## 1.17.0 - 2026-10-21

### Added (3)

#### REST API

- `closeUserDataStreamV2()` (`DELETE /sapi/v2/margin/listen-key`)
- `keepaliveUserDataStreamV2()` (`PUT /sapi/v2/margin/listen-key`)
- `startUserDataStreamV2()` (`POST /sapi/v2/margin/listen-key`)

### Changed (1)

#### REST API

- Added response schema `startUserDataStreamV2Response`

## 1.16.0 - 2026-10-15

### Changed (3)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.10.0`.
- Updated dependencies.
- Raised the minimum Go version to `1.26`.

## 1.15.1 - 2026-10-12

### Changed (8)

#### WebSocket Streams

- Modified response field `D`:
  - type `string` → `integer`
  - affected events:
    - `TradeDataStreamEventsResponse`
    - `executionReport`
- Modified response field `J`:
  - type `string` → `integer`
  - affected events:
    - `TradeDataStreamEventsResponse`
    - `executionReport`
- Modified response field `U`:
  - type `string` → `integer`
  - affected events:
    - `TradeDataStreamEventsResponse`
    - `executionReport`
- Modified response field `a`:
  - type `string` → `integer`
  - affected events:
    - `TradeDataStreamEventsResponse`
    - `executionReport`
- Modified response field `d`:
  - type `string` → `integer`
  - affected events:
    - `TradeDataStreamEventsResponse`
    - `executionReport`
- Modified response field `j`:
  - type `string` → `integer`
  - affected events:
    - `TradeDataStreamEventsResponse`
    - `executionReport`
- Modified response field `u`:
  - type `string` → `integer`
  - affected events:
    - `TradeDataStreamEventsResponse`
    - `executionReport`
- Modified response field `v`:
  - type `string` → `integer`
  - affected events:
    - `TradeDataStreamEventsResponse`
    - `executionReport`

## 1.15.0 - 2026-10-01

### Added (1)

#### REST API

- `queryMarginAccountsOpenOtootocoOrderLists()` (`GET /sapi/v1/margin/oto/openOrderList`)

### Changed (3)

#### REST API

- Modified response for `queryCrossMarginAccountDetails()` (`GET /sapi/v1/margin/account`):
  - property `totalOpenOrderLossInUSDT` deleted

- Removed response field `totalOpenOrderLossInUSDT`
  - affected events:
    - `queryCrossMarginAccountDetailsResponse`
- Added response schema `queryMarginAccountsOpenOtootocoOrderListsResponse`

## 1.14.0 - 2026-09-28

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.9.0`.

## 1.13.1 - 2026-09-09

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.8.1`.

## 1.13.0 - 2026-09-02

### Changed (28)

#### REST API

- Modified parameter `amount`:
  - type `float32` → `float64`
  - affected methods:
    - `liquidationLoanRepay()` (`POST /sapi/v1/margin/liquidation-loan/repay`)
- Modified parameter `icebergQty`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOrder()` (`POST /sapi/v1/margin/order`)
- Modified parameter `limitIcebergQty`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /sapi/v1/margin/order/oco`)
- Modified parameter `pendingAboveIcebergQty`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingAbovePrice`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingAboveStopPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingAboveTrailingDelta`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingBelowIcebergQty`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingBelowPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingBelowStopPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingBelowTrailingDelta`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingIcebergQty`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
- Modified parameter `pendingPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
- Modified parameter `pendingQuantity`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingStopPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
- Modified parameter `pendingTrailingDelta`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
- Modified parameter `price`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /sapi/v1/margin/order/oco`)
    - `marginAccountNewOrder()` (`POST /sapi/v1/margin/order`)
- Modified parameter `quantity`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /sapi/v1/margin/order/oco`)
    - `marginAccountNewOrder()` (`POST /sapi/v1/margin/order`)
- Modified parameter `quoteOrderQty`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOrder()` (`POST /sapi/v1/margin/order`)
- Modified parameter `stopIcebergQty`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /sapi/v1/margin/order/oco`)
- Modified parameter `stopLimitPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /sapi/v1/margin/order/oco`)
- Modified parameter `stopPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOco()` (`POST /sapi/v1/margin/order/oco`)
    - `marginAccountNewOrder()` (`POST /sapi/v1/margin/order`)
- Modified parameter `workingIcebergQty`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `workingPrice`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `workingQuantity`:
  - type `float32` → `float64`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified response for `getSmallLiabilityExchangeCoinList()` (`GET /sapi/v1/margin/exchange-small-liability`):
  - items.`liabilityQty`: type `float32` → `float64`
- Modified response for `marginManualLiquidation()` (`POST /sapi/v1/margin/manual-liquidation`):
  - `liabilityQty`: type `float32` → `float64`
- Modified response for `queryLiabilityCoinLeverageBracketInCrossMarginProMode()` (`GET /sapi/v1/margin/leverageBracket`):
  - items.`brackets`.items.`fastNum`: type `float32` → `float64`
  - items.`brackets`.items.`initialMarginRate`: type `float32` → `float64`
  - items.`brackets`.items.`maintenanceMarginRate`: type `float32` → `float64`
  - items.`brackets`.items.`maxDebt`: type `float32` → `float64`

## 1.12.1 - 2026-08-31

### Changed (2)

#### REST API

- Modified response for `queryCrossMarginAccountDetails()` (`GET /sapi/v1/margin/account`):
  - property `totalOpenOrderLossInUSDT` deleted

- Removed response field `totalOpenOrderLossInUSDT`
  - affected events:
    - `queryCrossMarginAccountDetailsResponse`

## 1.12.0 - 2026-08-28

### Changed (2)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.8.0`.
- Updated dependencies.

## 1.11.0 - 2026-08-19

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.7.0`.

## 1.10.0 - 2026-08-14

### Changed (1)

#### REST API

- Modified parameter `sideEffectType`:
  - enum added: `AUTO_BORROW_REPAY`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)

## 1.9.0 - 2026-07-15

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.6.0`.

## 1.8.0 - 2026-07-14

### Added (4)

#### REST API

- `exitSpecialKeyMode()` (`POST /sapi/v1/margin/exit-special-key-mode`)
- `liquidationLoanRepay()` (`POST /sapi/v1/margin/liquidation-loan/repay`)
- `queryLiquidationLoan()` (`GET /sapi/v1/margin/liquidation-loan`)
- `queryLiquidationLoanRepayHistory()` (`GET /sapi/v1/margin/liquidation-loan/repay-history`)

### Changed (30)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.4.0`.

#### REST API

- Added parameter `trailingDelta`
  - affected methods:
    - `marginAccountNewOrder()` (`POST /sapi/v1/margin/order`)
- Modified parameter `assetNames`:
  - type `array` → `string`
  - affected methods:
    - `smallLiabilityExchange()` (`POST /sapi/v1/margin/exchange-small-liability`)
- Modified parameter `isIsolated`:
  - enum added: `TRUE`, `FALSE`
  - affected methods:
    - `queryMarginAccountsAllOco()` (`GET /sapi/v1/margin/allOrderList`)
    - `queryMarginAccountsAllOrders()` (`GET /sapi/v1/margin/allOrders`)
    - `queryPreventedMatches()` (`GET /sapi/v1/margin/myPreventedMatches`)
    - `queryMarginAccountsTradeList()` (`GET /sapi/v1/margin/myTrades`)
    - `queryMarginAccountsOpenOco()` (`GET /sapi/v1/margin/openOrderList`)
    - `marginAccountCancelAllOpenOrdersOnASymbol()` (`DELETE /sapi/v1/margin/openOrders`)
    - `queryMarginAccountsOpenOrders()` (`GET /sapi/v1/margin/openOrders`)
    - `marginAccountCancelOrder()` (`DELETE /sapi/v1/margin/order`)
    - `queryMarginAccountsOrder()` (`GET /sapi/v1/margin/order`)
    - `marginAccountNewOrder()` (`POST /sapi/v1/margin/order`)
    - `marginAccountNewOco()` (`POST /sapi/v1/margin/order/oco`)
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
    - `marginAccountCancelOco()` (`DELETE /sapi/v1/margin/orderList`)
    - `queryMarginAccountsOco()` (`GET /sapi/v1/margin/orderList`)
    - `queryCurrentMarginOrderCountUsage()` (`GET /sapi/v1/margin/rateLimit/order`)
- Modified parameter `isIsolated`:
  - enum added: `TRUE`, `FALSE`
  - affected methods:
    - `marginAccountBorrowRepay()` (`POST /sapi/v1/margin/borrow-repay`)
- Modified parameter `isIsolated`:
  - type `boolean` → `string`
  - enum added: `TRUE`, `FALSE`
  - affected methods:
    - `getFutureHourlyInterestRate()` (`GET /sapi/v1/margin/next-hourly-interest-rate`)
- Modified parameter `pendingAboveTimeInForce`:
  - enum added: `GTC`, `IOC`, `FOK`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingAboveType`:
  - enum added: `LIMIT_MAKER`, `STOP_LOSS`, `STOP_LOSS_LIMIT`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingBelowTimeInForce`:
  - enum added: `GTC`, `IOC`, `FOK`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingBelowType`:
  - enum added: `LIMIT_MAKER`, `STOP_LOSS`, `STOP_LOSS_LIMIT`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingSide`:
  - enum added: `BUY`, `SELL`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `pendingTimeInForce`:
  - enum added: `GTC`, `IOC`, `FOK`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
- Modified parameter `pendingType`:
  - enum added: `LIMIT`, `MARKET`, `STOP_LOSS`, `STOP_LOSS_LIMIT`, `TAKE_PROFIT`, `TAKE_PROFIT_LIMIT`, `LIMIT_MAKER`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
- Modified parameter `permissionMode`:
  - enum added: `TRADE`, `READ`
  - affected methods:
    - `createSpecialKey()` (`POST /sapi/v1/margin/apiKey`)
- Modified parameter `selfTradePreventionMode`:
  - enum added: `EXPIRE_TAKER`, `EXPIRE_MAKER`, `EXPIRE_BOTH`, `NONE`
  - affected methods:
    - `marginAccountNewOrder()` (`POST /sapi/v1/margin/order`)
    - `marginAccountNewOco()` (`POST /sapi/v1/margin/order/oco`)
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `sideEffectType`:
  - enum added: `NO_SIDE_EFFECT`, `MARGIN_BUY`, `AUTO_REPAY`, `AUTO_BORROW_REPAY`
  - affected methods:
    - `marginAccountNewOrder()` (`POST /sapi/v1/margin/order`)
    - `marginAccountNewOco()` (`POST /sapi/v1/margin/order/oco`)
- Modified parameter `sideEffectType`:
  - enum added: `NO_SIDE_EFFECT`, `MARGIN_BUY`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `stopLimitTimeInForce`:
  - enum added: `GTC`, `FOK`, `IOC`
  - affected methods:
    - `marginAccountNewOco()` (`POST /sapi/v1/margin/order/oco`)
- Modified parameter `symbol`:
  - required: `true` → `false`
  - affected methods:
    - `marginAccountBorrowRepay()` (`POST /sapi/v1/margin/borrow-repay`)
- Modified parameter `type`:
  - enum added: `MARGIN`, `ISOLATED`
  - affected methods:
    - `queryMarginAvailableInventory()` (`GET /sapi/v1/margin/available-inventory`)
    - `marginManualLiquidation()` (`POST /sapi/v1/margin/manual-liquidation`)
- Modified parameter `type`:
  - enum added: `BORROW`, `REPAY`
  - affected methods:
    - `queryBorrowRepayRecordsInMarginAccount()` (`GET /sapi/v1/margin/borrow-repay`)
    - `marginAccountBorrowRepay()` (`POST /sapi/v1/margin/borrow-repay`)
- Modified parameter `type`:
  - enum added: `TRANSFER`, `BORROW`, `REPAY`, `BUY_INCOME`, `BUY_EXPENSE`, `SELL_INCOME`, `SELL_EXPENSE`, `TRADING_COMMISSION`, `BUY_LIQUIDATION`, `SELL_LIQUIDATION`, `REPAY_LIQUIDATION`, `OTHER_LIQUIDATION`, `LIQUIDATION_FEE`, `SMALL_BALANCE_CONVERT`, `COMMISSION_RETURN`, `SMALL_CONVERT`
  - affected methods:
    - `queryCrossIsolatedMarginCapitalFlow()` (`GET /sapi/v1/margin/capital-flow`)
- Modified parameter `type`:
  - enum added: `LIMIT`, `MARKET`, `STOP_LOSS`, `STOP_LOSS_LIMIT`, `TAKE_PROFIT`, `TAKE_PROFIT_LIMIT`, `LIMIT_MAKER`
  - affected methods:
    - `marginAccountNewOrder()` (`POST /sapi/v1/margin/order`)
- Modified parameter `type`:
  - enum added: `ROLL_IN`, `ROLL_OUT`
  - affected methods:
    - `getCrossMarginTransferHistory()` (`GET /sapi/v1/margin/transfer`)
- Modified parameter `workingSide`:
  - enum added: `BUY`, `SELL`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `workingTimeInForce`:
  - enum added: `GTC`, `IOC`, `FOK`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
- Modified parameter `workingTimeInForce`:
  - enum added: `GTC`, `IOC`, `FOK`
  - affected methods:
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified parameter `workingType`:
  - enum added: `LIMIT`, `LIMIT_MAKER`
  - affected methods:
    - `marginAccountNewOto()` (`POST /sapi/v1/margin/order/oto`)
    - `marginAccountNewOtoco()` (`POST /sapi/v1/margin/order/otoco`)
- Modified response for `queryMarginAvailableInventory()` (`GET /sapi/v1/margin/available-inventory`):
  - `assets`: property `MATIC` deleted
  - `assets`: property `SHIB` deleted
  - `assets`: property `STPT` deleted
  - `assets`: property `TVK` deleted

- Modified response for `queryCrossIsolatedMarginCapitalFlow()` (`GET /sapi/v1/margin/capital-flow`):
  - items: property `note` added
  - items: item property `note` added

## 1.7.0 - 2026-03-26

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.2.0`.

## 1.6.0 - 2026-03-16

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.1.0`.

## 1.5.0 - 2026-02-25

### Added (2)

#### REST API

- `GetMarginRestrictedAssets()` (`GET /sapi/v1/margin/restricted-asset`)
- `QueryPreventedMatches()` (`GET /sapi/v1/margin/myPreventedMatches`)

## 1.4.0 - 2026-02-13

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.0.0`.

## 1.3.0 - 2026-01-29

### Added (1)

#### REST API

- `GetMarginAssetRiskBasedLiquidationRatio()` (`GET /sapi/v1/margin/risk-based-liquidation-ratio`)

## 1.2.0 - 2026-01-23

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common` library to version `1.2.0`.

## 1.1.0 - 2026-01-13

### Changed (2)

- Updated `github.com/binance/binance-connector-go/common` library to version `1.1.0`.
- Updated directory name.

## 1.0.0 - 2025-12-17

- Initial release 
