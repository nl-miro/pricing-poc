# Pricing PoC

A demonstration environment modeling real-world payment complexity across retailers, financial institutions, and payment networks.

---

## Retailers

| Retailer       | Pricing Strategy   | Notes                                                                                                                                                           |
| -------------- | ------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **BoxClub**    | Uniform            | Single base price; discounts applied via promotional codes (may be payment-method specific). Operates a loyalty program which can give discounts on some items. |
| **CheapyMart** | Dual-tier          | Preferential pricing for cash and one-time card payments; surcharge applied to installment and alternative methods.                                             |
| **ShadyShop**  | Multi-tier         | Granular pricing differentiation across payment methods—cash, cards, installments, and digital wallets each carry distinct price points.                        |

---

## Financial Institutions

### Banks

| Bank          | Role                              |
| ------------- | --------------------------------- |
| **BankyBank** | Card issuer, installment provider |
| **OopsBank**  | Card issuer, installment provider |

### Non-Bank Lenders

| Institution              | Role                                     |
| ------------------------ | ---------------------------------------- |
| **SharkLoansAndSavings** | Consumer credit, point-of-sale financing |

---

## Payment Networks & Cards

### Bank-Issued Cards
Cards owned and issued by participating banks with installment capabilities.

| Network           | Issuing Banks       | Installments   |
| ----------------- | ------------------- | -------------- |
| **Passport Card** | BankyBank, OopsBank | 2-36 months    |
| **MainCard**      | BankyBank, OopsBank | 2-36 months    |

### Independent Cards
Cards issued directly by the payment network, independent of bank partnerships.

| Network           | Issuer            | Installments             |
| ----------------- | ----------------- | ------------------------ |
| **Espresso Card** | Espresso (direct) | Via SharkLoansAndSavings |

---

## Digital Payment Platforms

| Platform       | Type     | Notes                                                         |
| -------------- | -------- | ------------------------------------------------------------- |
| **MarioMoney** | E-wallet | Online payments, buyer protection, one-time transactions only |
