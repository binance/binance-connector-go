### Changelog

## 1.14.1 - 2026-12-03

### Changed (2)

- Modified response for `getFlexibleLoanLiquidationHistory()` (`GET /sapi/v2/loan/flexible/liquidation/history`):
  - `rows`.items: property `liquidationFeeCoin` added
  - `rows`.items: item property `liquidationFeeCoin` added

- Modified response field `rows`:
  - items: property `liquidationFeeCoin` added
  - items: item property `liquidationFeeCoin` added
  - affected events:
    - `getFlexibleLoanLiquidationHistoryResponse`

## 1.14.0 - 2026-10-23

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.11.0`.

## 1.13.0 - 2026-10-22

### Changed (4)

- Removed response schema `getLoanBorrowHistoryResponse`
- Removed response schema `getLoanRepaymentHistoryResponse`
- Removed response schema `getCryptoLoansIncomeHistoryResponse`
- Removed response schema `getLoanLtvAdjustmentHistoryResponse`

### Removed (4)

- `getCryptoLoansIncomeHistory()` (`GET /sapi/v1/loan/income`)
- `getLoanBorrowHistory()` (`GET /sapi/v1/loan/borrow/history`)
- `getLoanLtvAdjustmentHistory()` (`GET /sapi/v1/loan/ltv/adjustment/history`)
- `getLoanRepaymentHistory()` (`GET /sapi/v1/loan/repay/history`)

## 1.12.0 - 2026-10-15

### Changed (3)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.10.0`.
- Updated dependencies.
- Raised the minimum Go version to `1.26`.

## 1.11.0 - 2026-09-28

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.9.0`.

## 1.10.1 - 2026-09-09

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.8.1`.

## 1.10.0 - 2026-09-02

### Changed (4)

#### REST API

- Modified parameter `adjustmentAmount`:
  - type `float32` → `float64`
  - affected methods:
    - `flexibleLoanAdjustLtv()` (`POST /sapi/v2/loan/flexible/adjust/ltv`)
- Modified parameter `collateralAmount`:
  - type `float32` → `float64`
  - affected methods:
    - `flexibleLoanBorrow()` (`POST /sapi/v2/loan/flexible/borrow`)
- Modified parameter `loanAmount`:
  - type `float32` → `float64`
  - affected methods:
    - `flexibleLoanBorrow()` (`POST /sapi/v2/loan/flexible/borrow`)
- Modified parameter `repayAmount`:
  - type `float32` → `float64`
  - affected methods:
    - `flexibleLoanRepay()` (`POST /sapi/v2/loan/flexible/repay`)

## 1.9.0 - 2026-08-28

### Changed (2)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.8.0`.
- Updated dependencies.

## 1.8.0 - 2026-08-19

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.7.0`.

## 1.7.0 - 2026-07-15

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.6.0`.

## 1.6.0 - 2026-07-14

### Changed (4)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.4.0`.
- Modified parameter `direction`:
  - enum added: `ADDITIONAL`, `REDUCED`
  - affected methods:
    - `flexibleLoanAdjustLtv()` (`POST /sapi/v2/loan/flexible/adjust/ltv`)
- Modified parameter `repaymentType`:
  - enum added: `1`, `2`
  - affected methods:
    - `flexibleLoanRepay()` (`POST /sapi/v2/loan/flexible/repay`)
- Modified parameter `type`:
  - enum added: `borrowIn`, `collateralSpent`, `repayAmount`, `collateralReturn`, `addCollateral`, `removeCollateral`, `collateralReturnAfterLiquidation`
  - affected methods:
    - `getCryptoLoansIncomeHistory()` (`GET /sapi/v1/loan/income`)

### Removed (1)

- `checkCollateralRepayRateStableRate()` (`GET /sapi/v1/loan/repay/collateral/rate`)

## 1.5.0 - 2026-03-26

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.2.0`.

## 1.4.0 - 2026-03-16

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.1.0`.

## 1.3.0 - 2026-02-13

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common/v2` library to version `2.0.0`.

## 1.2.0 - 2026-01-29

### Changed (1)

- Updated `github.com/binance/binance-connector-go/common` library to version `1.2.0`.

## 1.1.0 - 2026-01-13

### Added (1)

- `GetFlexibleLoanInterestRateHistory()` (`GET /sapi/v2/loan/interestRateHistory`)

### Changed (2)

- Updated `github.com/binance/binance-connector-go/common` library to version `1.1.0`.
- Updated directory name.

## 1.0.0 - 2025-12-17

- Initial release 
