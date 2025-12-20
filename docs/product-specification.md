# Product Specification

## Overview

This system models payment method pricing across retailers with varying strategies—from uniform pricing to multi-tier structures based on payment type, card network, and issuing bank.

---

## Entities

### Retailers

**BoxClub** — Uniform pricing. Same price regardless of payment method. Sales via promotional codes (may be payment-method specific) or loyalty program membership discount.

**CheapyMart** — Dual-tier pricing. Lower price for cash/one-time card; surcharge for installments and alternatives.

**ShadyShop** — Multi-tier pricing. Distinct price points per method—cash, cards, installments, digital wallets.

### Financial Institutions

**Banks:** BankyBank, OopsBank — Card issuers with installment capabilities.

**Non-Bank Lenders:** SharkLoansAndSavings — Consumer credit, point-of-sale financing.

### Payment Networks

**Bank-Issued Cards** (installment-capable via issuing bank):
- Passport Card — BankyBank, OopsBank (2-36 months)
- MainCard — BankyBank, OopsBank (2-36 months)

**Independent Cards** (network-issued):
- Espresso Card — One-time only

**Digital Platforms:**
- MarioMoney — E-wallet, one-time transactions only

---

## Payment Methods

| Category     | Method         | Bank-Specific                 |
| ------------ | -------------- | ----------------------------- |
| Cash         | Cash           | —                             |
| Cash         | CashOnDelivery | —                             |
| Transfer     | BankTransfer   | —                             |
| Card         | Passport Card  | —                             |
| Card         | MainCard       | —                             |
| Card         | Espresso Card  | —                             |
| Installments | Passport Card  | BankyBank, OopsBank (2-36 mo) |
| Installments | MainCard       | BankyBank, OopsBank (2-36 mo) |
| Digital      | MarioMoney     | —                             |

---

## Problem Statement

Retailers apply different pricing strategies based on payment method. A single product may have multiple effective prices depending on how the customer pays.

**Core questions the system answers:**

1. **What's the cheapest price?** Given a product, find the lowest possible price across all retailers and payment methods.

2. **What's my price?** Given a product and specific payment method (e.g., "MainCard from BankyBank, 24 installments" or "crypto"), calculate the price at each retailer.

**This requires two pricing layers:**

1. **Retailer pricing strategy** — Defines price based on payment method used (uniform, dual-tier, multi-tier).

2. **Product pricing strategy** — Defines product-specific discounts (e.g., 10% off this item).

These layers must combine: a product may have a base discount, and the retailer's payment-method rules apply on top (or vice versa).

**Additional requirements:**
- Modeling payment method hierarchies (network → bank → installment terms)
- Comparing prices across all available payment methods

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
