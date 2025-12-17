# Pricing Architecture

## Overview

This document defines the architecture for handling pricing across multiple Croatian retailers with varying payment methods, card types, banks, and installment options.

## Domain Model

### Core Entities

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              PRICING ENGINE                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│  Product + Retailer + PaymentMethod + PaymentDetails → FinalPrice           │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Entity Definitions

#### Retailer
```
Retailer {
  id: string
  name: string
  pricingStrategy: PricingStrategy
  supportedPaymentMethods: PaymentMethod[]
  installmentOptions: InstallmentOption[]
  constraints: RetailerConstraints
}
```

#### PaymentMethod (Enum)
```
PaymentMethod {
  CASH                    // Gotovina
  CASH_ON_DELIVERY        // Pouzeće
  BANK_TRANSFER           // Virman
  CARD                    // One-time card payment
  INSTALLMENTS            // Obročno plaćanje
  PAYPAL
  KEKS_PAY
  CRYPTO
  VOUCHER
  LOYALTY_POINTS
}
```

#### CardType (Enum)
```
CardType {
  VISA
  VISA_PREMIUM
  VISA_INSPIRE
  VISA_BUSINESS
  VISA_DEBIT
  MASTERCARD
  MASTERCARD_CREDIT
  MASTERCARD_DEBIT
  MAESTRO
  DINERS
  AMERICAN_EXPRESS
  DISCOVER
}
```

#### Bank (Enum)
```
Bank {
  ANY                     // No specific bank (e.g., Diners, Amex)
  PBZ                     // Privredna banka Zagreb
  ZABA                    // Zagrebačka banka
  ERSTE                   // Erste & Steiermärkische
  OTP                     // OTP banka
  RBA                     // Raiffeisenbank Austria
  MBNET                   // MBNet member banks (collective)
  OTHER                   // Foreign/other banks
}
```

#### InstallmentRange (Enum)
```
InstallmentRange {
  ONE_TIME                // 1 (jednokratno)
  SHORT_TERM              // 2-12 months
  MEDIUM_TERM             // 13-24 months
  LONG_TERM               // 25-36 months
}
```

---

## Pricing Strategies by Retailer

### ADM.hr

```
ADMPricingStrategy {
  // Input prices
  basePrice: number                    // Price for installments
  oneTimeDiscountPercent: number       // Usually 7% for most products (optional)

  // Pricing rules
  installmentPrice: basePrice
  oneTimePrice: basePrice * (1 - oneTimeDiscountPercent / 100)

  // Example: basePrice = 100€, discount = 7%
  // installmentPrice = 100€
  // oneTimePrice = 93€

  // One-time payment methods that receive discount:
  discountedPaymentMethods: [
    CASH_ON_DELIVERY,
    BANK_TRANSFER,
    CARD (one-time),
    PAYPAL
  ]

  // Supported installments (use basePrice, no discount)
  installments: [
    { cardType: MAESTRO, bank: PBZ, range: [2-24] },
    { cardType: MASTERCARD, bank: ZABA, range: [2-24] },
    { cardType: VISA, bank: ZABA, range: [2-24] },
    { cardType: VISA, bank: PBZ, range: [2-24] },
    { cardType: VISA, bank: ERSTE, range: [2-12] },
    { cardType: VISA_PREMIUM, bank: ANY, range: [2-24] },
    { cardType: DINERS, bank: ANY, range: [2-36] },
  ]
}
```

### Advena.hr

```
AdvenaPricingStrategy {
  // Input prices (4 price tiers displayed)
  oneTimePrice: number
  installmentPrice_2_12: number
  installmentPrice_13_24: number
  installmentPrice_25_36: number

  // Price selection based on payment
  getPrice(paymentMethod, installmentCount): number {
    if (paymentMethod === ONE_TIME) return oneTimePrice
    if (installmentCount <= 12) return installmentPrice_2_12
    if (installmentCount <= 24) return installmentPrice_13_24
    return installmentPrice_25_36
  }

  // Supported installments by bank
  installments: [
    // ERSTE - up to 36 for all cards
    { cardType: [DINERS, VISA, MAESTRO, MASTERCARD], bank: ERSTE, range: [1-36] },

    // PBZ - up to 12
    { cardType: [VISA_INSPIRE, VISA_PREMIUM, MAESTRO], bank: PBZ, range: [1-12] },
    { cardType: MASTERCARD, bank: PBZ, range: [1] },  // one-time only

    // ZABA - up to 36 for Visa/MC, one-time for Maestro
    { cardType: [VISA, MASTERCARD], bank: ZABA, range: [1-36] },
    { cardType: MAESTRO, bank: ZABA, range: [1] },

    // OTP - one-time only
    { cardType: [VISA, MASTERCARD, MAESTRO], bank: OTP, range: [1] },

    // MBNet - up to 12
    { cardType: [VISA, MASTERCARD, MAESTRO], bank: MBNET, range: [1-12] },
  ]
}
```

### Aloalo.hr

```
AloaloPricingStrategy {
  // Input prices (2 price tiers)
  cashPrice: number              // Lower price for COD and Banking
  standardPrice: number          // Higher price for cards, installments, etc.

  // Constraints
  minInstallmentPurchase: 66.36  // EUR
  maxInstallments: 12            // All cards capped at 12

  // Pricing rules
  getPrice(paymentMethod): number {
    if (paymentMethod in [CASH_ON_DELIVERY, BANK_TRANSFER]) {
      return cashPrice           // Lower price
    }
    return standardPrice         // Higher price (cards, installments, crypto, etc.)
  }

  // Payment methods by price tier:
  cashPriceMethods: [
    CASH_ON_DELIVERY,
    BANK_TRANSFER
  ]

  standardPriceMethods: [
    CARD (one-time),
    INSTALLMENTS,
    KEKS_PAY,
    CRYPTO
  ]

  // Supported installments (use standardPrice)
  installments: [
    { cardType: AMERICAN_EXPRESS, bank: ANY, range: [1-12] },
    { cardType: DINERS, bank: ANY, range: [1-12] },
    { cardType: VISA_INSPIRE, bank: PBZ, range: [1-12] },
    { cardType: MAESTRO, bank: PBZ, range: [1-12] },
    { cardType: VISA, bank: ZABA, range: [1-12] },
    { cardType: MASTERCARD, bank: ZABA, range: [1-12] },
  ]

  // Additional payment methods
  supportsCrypto: true  // GoCrypto
  supportsKeksPay: true
}
```

### Bazzar.hr

```
BazzarPricingStrategy {
  // Input prices
  basePrice: number

  // Constraints
  minInstallmentPurchase: 200.00  // EUR
  maxCODWithoutAdvance: 270.00    // EUR
  installmentsWebOnly: true       // No installments in mobile app

  // Pricing rules
  oneTimePrice: basePrice
  installmentPrice: basePrice

  // Supported installments
  installments: [
    { cardType: DINERS, bank: ANY, range: [1-24] },
    { cardType: MASTERCARD_CREDIT, bank: ZABA, range: [1-12] },
    { cardType: VISA, bank: ZABA, range: [1-12] },
    { cardType: VISA, bank: PBZ, range: [1-12] },
    { cardType: VISA_PREMIUM, bank: PBZ, range: [1-12] },
  ]

  // Crypto support
  cryptoCoins: [BITCOIN, ETHEREUM, STELLAR, RIPPLE]

  // Additional
  supportsKeksPay: true
  supportsPayPal: true
  supportsVouchers: true
}
```

### BigBang.hr

```
BigBangPricingStrategy {
  // Input prices
  basePrice: number

  // Promo code system (payment method based discounts during sales)
  promoCode?: {
    code: string
    discountPercent?: number
    discountAmount?: number
    allowedPaymentMethods?: PaymentMethod[]  // e.g., [ONE_TIME_CARD, COD]
    maxInstallments?: number                 // e.g., 12, 24, or null for one-time only
    validFrom: Date
    validTo: Date
  }

  // Constraints (product-specific)
  productMaxInstallments: number?  // Override per product

  // Pricing rules
  getPrice(paymentMethod, promoCode?): number {
    if (promoCode && isValidPromoCode(promoCode, paymentMethod)) {
      return applyDiscount(basePrice, promoCode)
    }
    return basePrice
  }

  // Promo code validation
  isValidPromoCode(promoCode, paymentMethod): boolean {
    // Check if payment method is allowed for this promo
    if (promoCode.allowedPaymentMethods) {
      return promoCode.allowedPaymentMethods.includes(paymentMethod)
    }
    // Check installment restrictions
    if (promoCode.maxInstallments && isInstallment(paymentMethod)) {
      return installmentCount <= promoCode.maxInstallments
    }
    return true
  }

  // Base pricing (without promo)
  oneTimePrice: basePrice
  installmentPrice: basePrice  // No interest/fees

  // ONLINE installments
  onlineInstallments: [
    { cardType: VISA_PREMIUM, bank: PBZ, range: [1-36] },
    { cardType: DINERS, bank: ANY, range: [1-36] },
    { cardType: VISA, bank: PBZ, range: [1-36] },
    { cardType: MAESTRO, bank: PBZ, range: [1-36] },
    { cardType: MASTERCARD_CREDIT, bank: ZABA, range: [1-36] },
    { cardType: MASTERCARD_DEBIT, bank: ZABA, range: [1-24] },
  ]

  // OFFLINE (physical store) installments - extended options
  offlineInstallments: [
    ...onlineInstallments,
    { cardType: VISA, bank: ERSTE, range: [1-12] },
    { cardType: [MASTERCARD, VISA], bank: RBA, range: [1-12], minAmount: 39.82 },
    { cardType: [MASTERCARD, VISA], bank: OTP, range: [1-12] },
  ]

  // Vouchers
  vouchers: [
    { type: HT_VOUCHER, denominations: [25, 50, 70, 100, 140] },
    { type: BIGBANG_GIFT, denominations: [25, 50, 100, 200, 300, 700, 1000] },
    { type: SHOPPING_CENTER, providers: [CITY_CENTER_ONE, ARENA_CENTAR, SUPERNOVA] },
  ]

  // Loyalty
  loyaltyPrograms: [PBZ_PREMIUM_REWARDS, RBA_RBICA]

  supportsKeksPay: true
}
```

---

## Price Calculation Flow

```
┌──────────────────────────────────────────────────────────────────────────┐
│                         PRICE CALCULATION FLOW                            │
└──────────────────────────────────────────────────────────────────────────┘

1. INPUT
   ├── Product ID
   ├── Retailer ID
   ├── Payment Method
   ├── Card Type (if applicable)
   ├── Bank (if applicable)
   └── Installment Count (if applicable)

2. LOAD RETAILER PRICING DATA
   ├── Fetch base prices from retailer
   ├── Load retailer-specific pricing strategy
   └── Load product-specific overrides (if any)

3. VALIDATE PAYMENT OPTION
   ├── Check if payment method supported by retailer
   ├── Check if card+bank combo supports requested installments
   ├── Validate minimum purchase amounts
   └── Check product category restrictions

4. CALCULATE PRICE
   ├── Select appropriate price tier (one-time vs installment ranges)
   ├── Apply any one-time payment discounts
   └── Return final price

5. OUTPUT
   ├── Final price
   ├── Installment amount (if applicable)
   ├── Total amount
   └── Validation errors (if any)
```

---

## Data Structures

### PricingRequest

```typescript
interface PricingRequest {
  productId: string;
  retailerId: RetailerId;
  paymentMethod: PaymentMethod;
  cardDetails?: {
    cardType: CardType;
    bank: Bank;
    installmentCount?: number;
  };
  channel: 'ONLINE' | 'OFFLINE';
}
```

### PricingResponse

```typescript
interface PricingResponse {
  basePrice: number;
  finalPrice: number;
  currency: 'EUR';

  // For installments
  installmentDetails?: {
    count: number;
    monthlyAmount: number;
    totalAmount: number;
    interestRate: number;  // Usually 0 for these retailers
    fees: number;          // Usually 0
  };

  // Validation
  isValid: boolean;
  errors?: ValidationError[];

  // Metadata
  priceSource: 'BASE' | 'TIERED' | 'DISCOUNTED';
  restrictions?: string[];
}
```

### RetailerPricingConfig

```typescript
interface RetailerPricingConfig {
  retailerId: RetailerId;

  // Price input structure
  priceInputFormat:
    | 'BASE_WITH_DISCOUNT'      // ADM: base + discount% for one-time
    | 'TIERED_BY_INSTALLMENTS'  // Advena: 4 prices by installment range
    | 'TIERED_BY_PAYMENT'       // Aloalo: 2 prices by payment method
    | 'SINGLE'                  // Bazzar: same price for all
    | 'SINGLE_WITH_PROMO';      // BigBang: base + promo codes by payment method

  // For BASE_WITH_DISCOUNT format (e.g., ADM)
  // basePrice = installment price
  // oneTimePrice = basePrice * (1 - oneTimeDiscountPercent/100)
  defaultOneTimeDiscountPercent?: number;  // e.g., 7 for ADM

  // For TIERED_BY_INSTALLMENTS format (e.g., Advena)
  // Different prices for different installment ranges
  installmentPriceTiers?: InstallmentRange[];

  // For TIERED_BY_PAYMENT format (e.g., Aloalo)
  // Define which payment methods get the lower "cash" price
  cashPriceMethods?: PaymentMethod[];  // e.g., [CASH_ON_DELIVERY, BANK_TRANSFER]

  // For SINGLE_WITH_PROMO format (e.g., BigBang)
  // Promo codes can apply discounts restricted by payment method
  supportsPromoCodes?: boolean;
  promoCodeConfig?: {
    maxPerOrder: number;  // Usually 1
    canRestrictPaymentMethod: boolean;
    canRestrictInstallments: boolean;
  };

  // Constraints
  minInstallmentAmount?: number;
  maxCODAmount?: number;

  // Supported options
  installmentMatrix: InstallmentOption[];
  paymentMethods: PaymentMethod[];

  // Channel restrictions
  onlineOnly?: PaymentMethod[];
  offlineOnly?: PaymentMethod[];
}
```

### InstallmentOption

```typescript
interface InstallmentOption {
  cardTypes: CardType[];
  bank: Bank;
  minInstallments: number;
  maxInstallments: number;
  minAmount?: number;
  channel?: 'ONLINE' | 'OFFLINE' | 'BOTH';
}
```

---

## Pricing Input Formats Summary

| Retailer    | Format                     | Price Tiers              | Notes |
|-------------|----------------------------|--------------------------|-------|
| **ADM**     | BASE_WITH_DISCOUNT         | 1 base + discount%       | Installments=base, One-time=base×(1-7%) |
| **Advena**  | TIERED_BY_INSTALLMENTS     | 4 prices                 | One-time, 2-12, 13-24, 25-36 months |
| **Aloalo**  | TIERED_BY_PAYMENT          | 2 prices                 | Cash/Banking=lower, Cards/Installments=higher |
| **Bazzar**  | SINGLE                     | 1 price                  | Same for all payment methods |
| **BigBang** | SINGLE_WITH_PROMO          | 1 base + promo codes     | Promo codes can restrict by payment method |

### ADM Pricing Model Detail

```
Input from retailer:
├── basePrice: 1000€
└── oneTimeDiscountPercent: 7%  (optional, per product)

Output prices:
├── Installment price: 1000€
└── One-time price: 930€  (1000 × 0.93)
```

### Advena Pricing Model Detail

```
Input from retailer (4 separate prices):
├── oneTimePrice: 930€
├── installmentPrice_2_12: 950€
├── installmentPrice_13_24: 980€
└── installmentPrice_25_36: 1000€

Output: Select price based on payment method and installment count
```

### Aloalo Pricing Model Detail

```
Input from retailer (2 separate prices):
├── cashPrice: 930€         // For COD and Bank Transfer
└── standardPrice: 1000€    // For Cards, Installments, Crypto, KEKS Pay

Output prices by payment method:
├── Cash on Delivery: 930€
├── Bank Transfer: 930€
├── Card (one-time): 1000€
├── Installments: 1000€
├── KEKS Pay: 1000€
└── Crypto: 1000€
```

### BigBang Pricing Model Detail

```
Input from retailer:
├── basePrice: 1000€
└── promoCode?: {
      code: "JEDNOKRATNO20"
      discountPercent: 20
      allowedPaymentMethods: [ONE_TIME_CARD, COD, BANK_TRANSFER]
      maxInstallments: null  // one-time only
    }

Scenario A: No promo code
├── All payment methods: 1000€

Scenario B: With promo code "JEDNOKRATNO20" (one-time only)
├── Card (one-time): 800€  (20% off)
├── COD: 800€  (20% off)
├── Bank Transfer: 800€  (20% off)
├── Installments: NOT ELIGIBLE (promo requires one-time)
└── KEKS Pay: 800€  (20% off, if allowed)

Scenario C: With promo code restricting to max 12 installments
├── One-time: discounted price
├── 2-12 installments: discounted price
├── 13+ installments: NOT ELIGIBLE
```

**Promo Code Restrictions:**
- Can limit to specific payment methods
- Can limit maximum installment count
- Can restrict to one-time payment only
- Only one promo code per order

---

## Installment Matrix Summary

| Retailer     | Card            | Bank            | Max Install. | Min Amount | Notes |
|--------------|-----------------|-----------------|--------------|------------|-------|
| **ADM**      | Diners          | Any             | 36           | -          | 7% discount on one-time |
|              | Visa Premium    | Any             | 24           | -          | 7% discount on one-time |
|              | Visa            | PBZ/ZABA        | 24           | -          | 7% discount on one-time |
|              | Visa            | Erste           | 12           | -          | 7% discount on one-time |
|              | Mastercard      | ZABA            | 24           | -          | 7% discount on one-time |
|              | Maestro         | PBZ             | 24           | -          | 7% discount on one-time |
| **Advena**   | All             | Erste           | 36           | -          | |
|              | Visa/MC         | ZABA            | 36           | -          | |
|              | Visa/Maestro    | PBZ             | 12           | -          | |
|              | All             | OTP             | 1            | -          | One-time only |
|              | All             | MBNet           | 12           | -          | |
| **Aloalo**   | All             | All             | 12           | €66.36     | 2 prices: lower for COD/Banking |
| **Bazzar**   | Diners          | Any             | 24           | €200       | Web only |
|              | Visa/MC         | ZABA            | 12           | €200       | Web only |
|              | Visa            | PBZ             | 12           | €200       | Web only |
| **BigBang**  | Diners          | Any             | 36           | -          | Promo codes may restrict |
|              | Visa/Maestro    | PBZ             | 36           | -          | Promo codes may restrict |
|              | MC Credit       | ZABA            | 36           | -          | Promo codes may restrict |
|              | MC Debit        | ZABA            | 24           | -          | Promo codes may restrict |
|              | Visa            | Erste           | 12           | -          | Offline only |
|              | Visa/MC         | RBA             | 12           | €39.82     | Offline only |
|              | Visa/MC         | OTP             | 12           | -          | Offline only |

---

## Payment Method Support Summary

| Payment Method   | ADM | Advena | Aloalo | Bazzar | BigBang |
|------------------|-----|--------|--------|--------|---------|
| Cash             | -   | -      | -      | -      | -       |
| Cash on Delivery | ✓   | ✓      | ✓      | ✓*     | ✓       |
| Bank Transfer    | ✓   | ✓**    | ✓      | ✓      | ✓       |
| Card (one-time)  | ✓   | ✓      | ✓      | ✓      | ✓       |
| Installments     | ✓   | ✓      | ✓      | ✓***   | ✓       |
| PayPal           | ✓   | -      | -      | ✓      | -       |
| KEKS Pay         | -   | -      | ✓      | ✓      | ✓       |
| Crypto           | -   | -      | ✓      | ✓      | -       |
| Vouchers         | -   | -      | -      | ✓      | ✓       |
| Loyalty Points   | -   | -      | -      | -      | ✓       |

\* Advance payment may be required for orders >€270
\*\* Legal entities only for direct bank transfer
\*\*\* Web browser only, not mobile app

---

## Implementation Recommendations

### 1. Strategy Pattern
Use strategy pattern for retailer-specific pricing logic:

```typescript
interface PricingStrategy {
  calculatePrice(request: PricingRequest): PricingResponse;
  validatePaymentOption(request: PricingRequest): ValidationResult;
  getSupportedInstallments(cardType: CardType, bank: Bank): number[];
}

class ADMPricingStrategy implements PricingStrategy { ... }
class AdvenaPricingStrategy implements PricingStrategy { ... }
// etc.
```

### 2. Configuration-Driven
Store retailer configurations in database/config files for easy updates:

```yaml
retailers:
  adm:
    min_installment_amount: null
    price_tiers: single
    installments:
      - card: diners
        bank: any
        max: 36
      # ...
```

### 3. Validation Layer
Implement comprehensive validation:
- Payment method supported by retailer
- Card+Bank combination valid
- Installment count within allowed range
- Minimum amount requirements met
- Channel restrictions (online/offline)
- Product category restrictions

### 4. Caching
Cache retailer configurations and installment matrices as they change infrequently.

### 5. Audit Trail
Log all price calculations for debugging and compliance.
