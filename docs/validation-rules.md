# Validation Rules Reference

All rules are implemented in `pkg/en16931/validate.go` and enforced by
`en16931.Validate()`. Rules follow the EN 16931-1 standard naming.

## Document-Level Rules (BR-*)

| Rule | Field | Description |
|------|-------|-------------|
| BR-1 | BT-24 SpecificationIdentifier | Required |
| BR-2 | BT-1 Number | Required |
| BR-3 | BT-2 IssueDate | Required |
| BR-4 | BT-3 TypeCode | Required, valid UNTDID 1001 code |
| BR-5 | BT-5 CurrencyCode | Required, valid ISO 4217 code |
| BR-6 | BT-27 Seller.Name | Required |
| BR-7 | BT-44 Buyer.Name | Required |
| BR-9 | BT-40 Seller.Address.CountryCode | Required |
| BR-11 | BT-55 Buyer.Address.CountryCode | Required |
| BR-12 | BG-22 LineTotalAmount | Must equal sum of line net amounts |
| BR-13 | BG-22 TaxExclusiveAmount | Must equal LineTotalAmount - Allowances + Charges |
| BR-14 | BG-22 TaxInclusiveAmount | Must equal TaxExclusiveAmount + TaxAmount |
| BR-15 | BG-22 DueAmount | Must equal TaxInclusiveAmount - Prepaid + Rounding |
| BR-16 | BG-25 Lines | At least one invoice line required |
| BR-17 | BT-59 Payee.Name | Required when Payee is provided |

## Line-Level Rules (BR-*)

| Rule | Field | Description |
|------|-------|-------------|
| BR-21 | BT-126 Line.ID | Required |
| BR-22 | BT-129 Line.Quantity | Required, non-zero |
| BR-23 | BT-130 Line.UnitCode | Required |
| BR-25 | BT-153 Line.Item.Name | Required |
| BR-27 | BT-146 Line.Price.NetPrice | Must not be negative |
| BR-28 | BT-148 Line.Price.GrossPrice | Must not be negative |
| BR-31 | BT-92 Allowance.Amount | Must not be negative |
| BR-32 | BT-95 Allowance.TaxCategoryCode | Must be valid |
| BR-33 | BT-97/98 Allowance reason | Must have reason or reason code |
| BR-36 | BT-99 Charge.Amount | Must not be negative |
| BR-37 | BT-102 Charge.TaxCategoryCode | Must be valid |
| BR-38 | BT-104/105 Charge reason | Must have reason or reason code |
| BR-41 | Line Allowance.Amount | Must not be negative |
| BR-43 | Line Charge.Amount | Must not be negative |

## Payment Rules (BR-*)

| Rule | Field | Description |
|------|-------|-------------|
| BR-49 | BT-81 PaymentInstructions.TypeCode | Required |
| BR-50 | BT-84 CreditTransfer.AccountID | Required for credit transfer |
| BR-51 | BT-89 DirectDebit.MandateReference | Required for SEPA direct debit |
| BR-61 | BG-17 CreditTransfers | At least one account for credit transfer |
| BR-62 | BT-34-1 Seller.ElectronicAddress.SchemeID | Required when present |
| BR-63 | BT-34 Seller.ElectronicAddress.Address | Required when present |
| BR-64 | BT-49-1 Buyer.ElectronicAddress.SchemeID | Required when present |

## Computed Rules (BR-CO-*)

| Rule | Field | Description |
|------|-------|-------------|
| BR-CO-04 | Line.Tax.CategoryCode | Must be valid |
| BR-CO-11 | AllowanceTotalAmount | Must equal sum of document allowances |
| BR-CO-12 | ChargeTotalAmount | Must equal sum of document charges |
| BR-CO-13 | TaxAmount | Must equal sum of tax breakdown amounts |
| BR-CO-14 | TaxBreakdown.CategoryCode | Must be valid |
| BR-CO-26 | Seller identifiers | Must have VAT, tax reg, or legal reg ID |

## Tax Category Rules

| Rule | Category | Description |
|------|----------|-------------|
| BR-S-05 | S (Standard) | Rate must be > 0 |
| BR-Z-05 | Z (Zero) | Rate must be 0 |
| BR-Z-06 | Z (Zero) | Tax amount must be 0 |
| BR-E-05 | E (Exempt) | Rate must be 0 |
| BR-E-06 | E (Exempt) | Tax amount must be 0 |
| BR-E-10 | E (Exempt) | Must have exemption reason or code |
| BR-AE-05 | AE (Reverse charge) | Rate must be 0 |
| BR-AE-06 | AE (Reverse charge) | Tax amount must be 0 |
| BR-AE-10 | AE (Reverse charge) | Must have exemption reason or code |
| BR-G-05 | G (Export) | Rate must be 0 |
| BR-G-06 | G (Export) | Tax amount must be 0 |
| BR-K-05 | K (Intra-community) | Rate must be 0 |
| BR-K-06 | K (Intra-community) | Tax amount must be 0 |
| BR-O-05 | O (Outside scope) | Rate must be 0 |
| BR-O-06 | O (Outside scope) | Tax amount must be 0 |

## France-Specific Rules (BR-FR-*)

| Rule | Field | Description |
|------|-------|-------------|
| BR-FR-01 | BT-30 Seller SIREN/SIRET | French seller must have SIREN/SIRET (scheme 0002 or 0009) |
| BR-FR-02 | BT-31 Seller VAT | Must match `FRxx999999999` format |
| BR-FR-03 | Tax Rate | Must be a standard French VAT rate (20%, 10%, 5.5%, 2.1%) |
