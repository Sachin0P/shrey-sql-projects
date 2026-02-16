# DBMS Project Synopsis (Updated for Implementation)

## 1. Project Title

**Stock Portfolio and Trading Management System**

## 2. Course Details

- Course Name and Code: UCS310 - Database Management Systems
- Degree and Year: B.Tech (2nd Year)
- Academic Year: 2025-2026

## 3. Introduction

This project implements a database-driven stock trading and portfolio management system as a web application. It centralizes investor records, stock details, trade entries, holdings, and analytical reports.

The practical implementation uses **Go** for backend logic and **SQLite** as the relational database. The solution reduces manual tracking errors, provides data consistency through constraints, and supports report generation using SQL queries.

## 4. Problem Statement

Manual portfolio tracking through spreadsheets or disconnected apps causes:

- inaccurate transaction history,
- duplicate or missing records,
- slow profit/loss analysis,
- poor report generation.

The project solves this by providing a normalized relational database with transactional update logic for buy/sell operations.

## 5. Objectives

- Design and implement normalized schema for investors, stocks, portfolios, holdings, and transactions.
- Enforce data integrity using keys, checks, unique constraints, and foreign keys.
- Implement BUY/SELL workflows with transaction-safe updates.
- Generate reports for portfolio and sector-wise performance.
- Build a usable web interface for DBMS operations.

## 6. Scope

### Included

- Investor management
- Stock management
- Trading transactions (BUY/SELL)
- Auto holdings update
- Transaction history
- Sector-wise report and dashboard metrics

### Excluded

- Live stock market API integration
- Authentication/authorization
- Advanced charting and external broker integration

## 7. Proposed System Description

The system contains these modules:

- **Dashboard Module**: high-level counts and market value summary.
- **User Management Module**: add/list investors.
- **Stock Information Module**: add/list stocks with current price.
- **Trading Module**: execute BUY/SELL with validation.
- **Holdings Module**: maintain quantity and weighted average buy price per stock.
- **Reports Module**: sector-wise invested amount, current value, and unrealized P/L.

## 8. Database Design

### 8.1 Entities

- `investors`
- `stocks`
- `portfolios`
- `holdings`
- `trades`
- `transaction_logs`

### 8.2 Relational Schema

- `investors(investor_id PK, name, email UNIQUE, phone, dob, pan_no UNIQUE)`
- `stocks(stock_id PK, symbol UNIQUE, stock_name, sector, current_price)`
- `portfolios(portfolio_id PK, investor_id FK, portfolio_name, created_date)`
- `holdings(holding_id PK, portfolio_id FK, stock_id FK, total_quantity, avg_buy_price, UNIQUE(portfolio_id, stock_id))`
- `trades(trade_id PK, investor_id FK, stock_id FK, trans_type CHECK(BUY/SELL), quantity, price, trans_date)`
- `transaction_logs(log_id PK, trade_id FK, log_message, created_at)`

## 9. Normalization

- **1NF**: atomic fields and no repeating groups.
- **2NF**: separated stock/investor masters from transactional data.
- **3NF**: no transitive dependencies in transaction and holdings tables.
- **BCNF intent**: determinants are candidate keys in master and transactional relations.

## 10. Implementation Details

### 10.1 SQL Layer

- `CREATE TABLE` with PK, FK, UNIQUE, CHECK, NOT NULL constraints.
- Queries for joins, holdings, transaction history, and sector analytics.

### 10.2 Application Layer (Go)

- HTTP server with routes for dashboard, trade, transactions, and reports.
- BUY/SELL logic inside SQL transactions.
- Sell validation to block quantity greater than current holdings.
- Automatic holdings recalculation:
  - BUY: weighted average update.
  - SELL: quantity decrease and average reset when quantity reaches zero.

## 11. Transaction Management and Concurrency

- Uses explicit transaction flow in Go:
  - start transaction,
  - perform inserts/updates,
  - commit on success,
  - rollback on failure.
- Ensures consistency for multi-step trading operations.

## 12. Tools and Technologies Used

- Language: Go
- DBMS: SQLite
- Driver: `modernc.org/sqlite`
- Frontend: HTML templates and CSS
- Platform: Windows/Linux/macOS compatible runtime

## 13. Expected Outcomes

- Working website implementing DBMS concepts from synopsis.
- Consistent and queryable stock portfolio data.
- Automated holdings and transaction management.
- Reliable reporting for investment analysis.

## 14. Conclusion

The project successfully bridges DBMS theory and practical implementation by delivering a complete Go + SQLite web application for stock portfolio management. It demonstrates normalization, constraints, transactional integrity, and reporting in a usable system.
