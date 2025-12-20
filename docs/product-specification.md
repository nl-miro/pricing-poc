# Product Specification

## Overview

This system models payment method pricing across retailers with varying strategies—from uniform pricing to multi-tier structures based on payment type, card network, and issuing bank.

---

## Entities

### Retailers

| Retailer   | Pricing Strategy   | Description                                                                                           |
| ---------- | ------------------ | ----------------------------------------------------------------------------------------------------- |
| BoxClub    | Uniform            | Single base price. Discounts via promotional codes (may be payment-method specific). Loyalty program. |
| CheapyMart | Dual-tier          | Lower price for cash/one-time card; higher for installments and alternatives.                         |
| ShadyShop  | Multi-tier         | Distinct price points per payment method—cash, cards, installments, digital wallets.                  |

### Financial Institutions

**Banks**

| Bank      | Capabilities                      |
| --------- | --------------------------------- |
| BankyBank | Card issuer, installment provider |
| OopsBank  | Card issuer, installment provider |

**Non-Bank Lenders**

| Institution          | Capabilities                             |
| -------------------- | ---------------------------------------- |
| SharkLoansAndSavings | Consumer credit, point-of-sale financing |

### Payment Networks & Cards

**Bank-Issued Cards** — Owned by participating banks, installment-capable.

| Network       | Issuers             | Installments   |
| ------------- | ------------------- | -------------- |
| Passport Card | BankyBank, OopsBank | 2-36 months    |
| MainCard      | BankyBank, OopsBank | 2-36 months    |

**Independent Cards** — Issued directly by the network.

| Network       | Issuer            | Installments             |
| ------------- | ----------------- | ------------------------ |
| Espresso Card | Espresso (direct) | Via SharkLoansAndSavings |

### Digital Payment Platforms

| Platform   | Type     | Notes                      |
| ---------- | -------- | -------------------------- |
| MarioMoney | E-wallet | One-time transactions only |

---

## Payment Methods

| Category        | Method         | Bank-Specific                 |
| --------------- | -------------- | ----------------------------- |
| Cash            | Cash           | —                             |
| Cash            | CashOnDelivery | —                             |
| Transfer        | BankTransfer   | —                             |
| Card (one-time) | Passport Card  | BankyBank, OopsBank           |
| Card (one-time) | MainCard       | BankyBank, OopsBank           |
| Card (one-time) | Espresso Card  | —                             |
| Installments    | Passport Card  | BankyBank, OopsBank (2-36 mo) |
| Installments    | MainCard       | BankyBank, OopsBank (2-36 mo) |
| Installments    | Espresso Card  | Via SharkLoansAndSavings      |
| Digital         | MarioMoney     | —                             |

---

## Problem Statement

Retailers apply different pricing strategies based on payment method. A single product may have multiple effective prices depending on how the customer pays. The system must:

1. Model payment method hierarchies (network → bank → installment terms)
2. Support retailer-specific pricing rules
3. Calculate final price given product + payment method

---

## Requirements

### Functional

- Define retailers with configurable pricing strategies
- Define payment methods with network/bank/installment attributes
- Calculate price for a given (retailer, product, payment method) tuple
- Support promotional discounts tied to payment methods

### Non-Functional

- Extensible to new retailers, banks, and payment networks
- Auditable pricing decisions

---

## Out of Scope

- Transaction processing
- Payment gateway integration
- User authentication
