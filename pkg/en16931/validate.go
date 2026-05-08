package en16931

import (
	"fmt"
	"regexp"
	"strings"
)

// ValidationError represents a single validation rule violation.
type ValidationError struct {
	Rule    string `json:"rule"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("[%s] %s: %s", e.Rule, e.Field, e.Message)
}

// ValidationResult holds the outcome of invoice validation.
type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Errors []ValidationError `json:"errors,omitempty"`
}

func (r *ValidationResult) addError(rule, field, msg string) {
	r.Errors = append(r.Errors, ValidationError{Rule: rule, Field: field, Message: msg})
	r.Valid = false
}

// Validate checks an Invoice against EN 16931 business rules.
// Returns a ValidationResult containing all violations found.
func Validate(inv *Invoice) *ValidationResult {
	r := &ValidationResult{Valid: true}

	validateDocumentLevel(inv, r)
	validateSeller(inv, r)
	validateBuyer(inv, r)
	validateTotals(inv, r)
	validateTaxBreakdown(inv, r)
	validateLines(inv, r)
	validatePayment(inv, r)
	validateAllowancesCharges(inv, r)
	validateFrenchRules(inv, r)

	return r
}

func validateDocumentLevel(inv *Invoice, r *ValidationResult) {
	// BR-1: An Invoice shall have a Specification identifier.
	if inv.ProcessControl.SpecificationIdentifier == "" {
		r.addError("BR-1", "ProcessControl.SpecificationIdentifier", "Invoice shall have a Specification identifier (BT-24)")
	}

	// BR-2: An Invoice shall have an Invoice number.
	if inv.Number == "" {
		r.addError("BR-2", "Number", "Invoice shall have an Invoice number (BT-1)")
	}

	// BR-3: An Invoice shall have an Invoice issue date.
	if inv.IssueDate.IsZero() {
		r.addError("BR-3", "IssueDate", "Invoice shall have an Invoice issue date (BT-2)")
	}

	// BR-4: An Invoice shall have an Invoice type code.
	if inv.TypeCode == "" {
		r.addError("BR-4", "TypeCode", "Invoice shall have an Invoice type code (BT-3)")
	} else if !ValidInvoiceTypeCodes[inv.TypeCode] {
		r.addError("BR-4", "TypeCode", fmt.Sprintf("Invoice type code '%s' is not a valid UNTDID 1001 code", inv.TypeCode))
	}

	// BR-5: An Invoice shall have an Invoice currency code.
	if inv.CurrencyCode == "" {
		r.addError("BR-5", "CurrencyCode", "Invoice shall have an Invoice currency code (BT-5)")
	} else if !isValidCurrencyCode(string(inv.CurrencyCode)) {
		r.addError("BR-5", "CurrencyCode", fmt.Sprintf("Currency code '%s' is not a valid ISO 4217 code", inv.CurrencyCode))
	}

	// BR-6: An Invoice shall have a Seller name.
	// (checked in validateSeller)

	// BR-7: An Invoice shall have a Buyer name.
	// (checked in validateBuyer)

	// BR-8: An Invoice shall have a Seller postal address.
	// (checked in validateSeller)

	// BR-9: An Invoice shall have a Seller country code.
	// (checked in validateSeller)

	// BR-10: An Invoice shall have a Buyer postal address.
	// (checked in validateBuyer)

	// BR-11: Buyer country code is mandatory.
	// (checked in validateBuyer)

	// BR-16: An Invoice shall have at least one Invoice line.
	if len(inv.Lines) == 0 {
		r.addError("BR-16", "Lines", "Invoice shall have at least one Invoice line (BG-25)")
	}

	// BR-17: The Payee name shall be provided if payee differs from seller.
	if inv.Payee != nil && inv.Payee.Name == "" {
		r.addError("BR-17", "Payee.Name", "Payee name (BT-59) is mandatory when Payee is provided")
	}
}

func validateSeller(inv *Invoice, r *ValidationResult) {
	// BR-6: Seller name.
	if inv.Seller.Name == "" {
		r.addError("BR-6", "Seller.Name", "Invoice shall have a Seller name (BT-27)")
	}

	// BR-8: Seller postal address.
	// Address is a struct so always present — check country code.

	// BR-9: Seller country code.
	if inv.Seller.Address.CountryCode == "" {
		r.addError("BR-9", "Seller.Address.CountryCode", "Seller postal address shall have a country code (BT-40)")
	}

	// BR-CO-26: Seller shall have at least a VAT identifier or a tax registration or a legal ID.
	hasVAT := inv.Seller.VATIdentifier != ""
	hasTaxReg := inv.Seller.TaxRegistrationID != ""
	hasLegalID := inv.Seller.LegalRegistrationID != ""
	if !hasVAT && !hasTaxReg && !hasLegalID {
		r.addError("BR-CO-26", "Seller", "Seller shall have a VAT identifier (BT-31), tax registration (BT-32), or legal registration (BT-30)")
	}

	// BR-62: Seller electronic address shall have a scheme identifier.
	if inv.Seller.ElectronicAddress != nil {
		if inv.Seller.ElectronicAddress.SchemeID == "" {
			r.addError("BR-62", "Seller.ElectronicAddress.SchemeID", "Seller electronic address scheme identifier is mandatory (BT-34-1)")
		}
		if inv.Seller.ElectronicAddress.Address == "" {
			r.addError("BR-63", "Seller.ElectronicAddress.Address", "Seller electronic address is mandatory (BT-34)")
		}
	}
}

func validateBuyer(inv *Invoice, r *ValidationResult) {
	// BR-7: Buyer name.
	if inv.Buyer.Name == "" {
		r.addError("BR-7", "Buyer.Name", "Invoice shall have a Buyer name (BT-44)")
	}

	// BR-11: Buyer country code.
	if inv.Buyer.Address.CountryCode == "" {
		r.addError("BR-11", "Buyer.Address.CountryCode", "Buyer postal address shall have a country code (BT-55)")
	}

	// BR-64: Buyer electronic address shall have a scheme identifier.
	if inv.Buyer.ElectronicAddress != nil {
		if inv.Buyer.ElectronicAddress.SchemeID == "" {
			r.addError("BR-64", "Buyer.ElectronicAddress.SchemeID", "Buyer electronic address scheme identifier is mandatory (BT-49-1)")
		}
	}
}

func validateTotals(inv *Invoice, r *ValidationResult) {
	// BR-12: Sum of line net amounts = invoice total without VAT before allowances/charges.
	var sumLineNet int64
	for _, l := range inv.Lines {
		sumLineNet += l.NetAmount
	}
	expectedTaxExclusive := sumLineNet - inv.Totals.AllowanceTotalAmount + inv.Totals.ChargeTotalAmount
	if inv.Totals.LineTotalAmount != sumLineNet {
		r.addError("BR-12", "Totals.LineTotalAmount",
			fmt.Sprintf("Sum of Invoice line net amounts (%d) shall equal Line total amount (%d)", sumLineNet, inv.Totals.LineTotalAmount))
	}

	// BR-13: Invoice total without VAT = line total - allowances + charges.
	if inv.Totals.TaxExclusiveAmount != expectedTaxExclusive {
		r.addError("BR-13", "Totals.TaxExclusiveAmount",
			fmt.Sprintf("Invoice total without VAT (%d) shall equal LineTotalAmount (%d) - AllowanceTotalAmount (%d) + ChargeTotalAmount (%d) = %d",
				inv.Totals.TaxExclusiveAmount, inv.Totals.LineTotalAmount, inv.Totals.AllowanceTotalAmount, inv.Totals.ChargeTotalAmount, expectedTaxExclusive))
	}

	// BR-14: Invoice total with VAT = total without VAT + total VAT.
	expectedTaxInclusive := inv.Totals.TaxExclusiveAmount + inv.Totals.TaxAmount
	if inv.Totals.TaxInclusiveAmount != expectedTaxInclusive {
		r.addError("BR-14", "Totals.TaxInclusiveAmount",
			fmt.Sprintf("Invoice total with VAT (%d) shall equal TaxExclusiveAmount (%d) + TaxAmount (%d) = %d",
				inv.Totals.TaxInclusiveAmount, inv.Totals.TaxExclusiveAmount, inv.Totals.TaxAmount, expectedTaxInclusive))
	}

	// BR-15: Amount due = total with VAT - prepaid + rounding.
	expectedDue := inv.Totals.TaxInclusiveAmount - inv.Totals.PrepaidAmount + inv.Totals.RoundingAmount
	if inv.Totals.DueAmount != expectedDue {
		r.addError("BR-15", "Totals.DueAmount",
			fmt.Sprintf("Amount due (%d) shall equal TaxInclusiveAmount (%d) - PrepaidAmount (%d) + RoundingAmount (%d) = %d",
				inv.Totals.DueAmount, inv.Totals.TaxInclusiveAmount, inv.Totals.PrepaidAmount, inv.Totals.RoundingAmount, expectedDue))
	}

	// BR-CO-10: Sum of line net amounts shall equal LineTotalAmount.
	// (already covered by BR-12)

	// BR-CO-11: Sum of allowances at document level.
	var sumAllowances int64
	for _, a := range inv.Allowances {
		sumAllowances += a.Amount
	}
	if inv.Totals.AllowanceTotalAmount != sumAllowances {
		r.addError("BR-CO-11", "Totals.AllowanceTotalAmount",
			fmt.Sprintf("Sum of document level allowances (%d) shall equal AllowanceTotalAmount (%d)", sumAllowances, inv.Totals.AllowanceTotalAmount))
	}

	// BR-CO-12: Sum of charges at document level.
	var sumCharges int64
	for _, c := range inv.Charges {
		sumCharges += c.Amount
	}
	if inv.Totals.ChargeTotalAmount != sumCharges {
		r.addError("BR-CO-12", "Totals.ChargeTotalAmount",
			fmt.Sprintf("Sum of document level charges (%d) shall equal ChargeTotalAmount (%d)", sumCharges, inv.Totals.ChargeTotalAmount))
	}

	// BR-CO-13: Invoice total VAT = sum of tax breakdown VAT amounts.
	var sumTaxAmounts int64
	for _, tb := range inv.TaxBreakdown {
		sumTaxAmounts += tb.TaxAmount
	}
	if inv.Totals.TaxAmount != sumTaxAmounts {
		r.addError("BR-CO-13", "Totals.TaxAmount",
			fmt.Sprintf("Invoice total VAT (%d) shall equal sum of VAT breakdown amounts (%d)", inv.Totals.TaxAmount, sumTaxAmounts))
	}
}

func validateTaxBreakdown(inv *Invoice, r *ValidationResult) {
	// BR-CO-14: Each VAT breakdown shall have a VAT category tax amount.
	for i, tb := range inv.TaxBreakdown {
		field := fmt.Sprintf("TaxBreakdown[%d]", i)

		if !ValidTaxCategoryCodes[tb.CategoryCode] {
			r.addError("BR-CO-14", field+".CategoryCode",
				fmt.Sprintf("VAT category code '%s' is not valid", tb.CategoryCode))
		}

		// BR-45: Each VAT breakdown shall have a VAT category taxable amount.
		// (taxable amount is always present as int64, 0 is valid)

		// BR-46: Each VAT breakdown shall have a VAT category tax amount.
		// (tax amount is always present as int64)

		// BR-47: VAT category code S requires rate > 0.
		if tb.CategoryCode == TaxStandardRate && tb.Rate <= 0 {
			r.addError("BR-S-05", field+".Rate",
				"Standard rate (S) VAT breakdown must have a rate greater than zero")
		}

		// BR-Z: Zero rate category must have rate = 0.
		if tb.CategoryCode == TaxZeroRate && tb.Rate != 0 {
			r.addError("BR-Z-05", field+".Rate",
				"Zero rated (Z) VAT breakdown must have a rate of zero")
		}
		if tb.CategoryCode == TaxZeroRate && tb.TaxAmount != 0 {
			r.addError("BR-Z-06", field+".TaxAmount",
				"Zero rated (Z) VAT breakdown tax amount must be zero")
		}

		// BR-E: Exempt category must have rate = 0 and reason.
		if tb.CategoryCode == TaxExempt {
			if tb.Rate != 0 {
				r.addError("BR-E-05", field+".Rate", "Exempt (E) VAT breakdown must have a rate of zero")
			}
			if tb.TaxAmount != 0 {
				r.addError("BR-E-06", field+".TaxAmount", "Exempt (E) VAT breakdown tax amount must be zero")
			}
			if tb.ExemptionReason == "" && tb.ExemptionReasonCode == "" {
				r.addError("BR-E-10", field, "Exempt (E) VAT breakdown must have an exemption reason or code")
			}
		}

		// BR-AE: Reverse charge must have rate = 0.
		if tb.CategoryCode == TaxReverseCharge {
			if tb.Rate != 0 {
				r.addError("BR-AE-05", field+".Rate", "Reverse charge (AE) VAT breakdown must have a rate of zero")
			}
			if tb.TaxAmount != 0 {
				r.addError("BR-AE-06", field+".TaxAmount", "Reverse charge (AE) VAT breakdown tax amount must be zero")
			}
			if tb.ExemptionReason == "" && tb.ExemptionReasonCode == "" {
				r.addError("BR-AE-10", field, "Reverse charge (AE) VAT breakdown must have an exemption reason or code")
			}
		}

		// BR-G: Export outside EU must have rate = 0.
		if tb.CategoryCode == TaxExportOutsideEU {
			if tb.Rate != 0 {
				r.addError("BR-G-05", field+".Rate", "Export (G) VAT breakdown must have a rate of zero")
			}
			if tb.TaxAmount != 0 {
				r.addError("BR-G-06", field+".TaxAmount", "Export (G) VAT breakdown tax amount must be zero")
			}
		}

		// BR-K: Intra-community supply must have rate = 0.
		if tb.CategoryCode == TaxIntraEU {
			if tb.Rate != 0 {
				r.addError("BR-K-05", field+".Rate", "Intra-community (K) VAT breakdown must have a rate of zero")
			}
			if tb.TaxAmount != 0 {
				r.addError("BR-K-06", field+".TaxAmount", "Intra-community (K) VAT breakdown tax amount must be zero")
			}
		}

		// BR-O: Outside scope must have rate = 0.
		if tb.CategoryCode == TaxOutsideScope {
			if tb.Rate != 0 {
				r.addError("BR-O-05", field+".Rate", "Outside scope (O) VAT breakdown must have a rate of zero")
			}
			if tb.TaxAmount != 0 {
				r.addError("BR-O-06", field+".TaxAmount", "Outside scope (O) VAT breakdown tax amount must be zero")
			}
		}
	}
}

func validateLines(inv *Invoice, r *ValidationResult) {
	for i, l := range inv.Lines {
		field := fmt.Sprintf("Lines[%d]", i)

		// BR-21: Each Invoice line shall have an Invoice line identifier.
		if l.ID == "" {
			r.addError("BR-21", field+".ID", "Invoice line shall have an identifier (BT-126)")
		}

		// BR-22: Each Invoice line shall have an Invoiced quantity.
		if l.Quantity == "" || l.Quantity == "0" {
			r.addError("BR-22", field+".Quantity", "Invoice line shall have an invoiced quantity (BT-129)")
		}

		// BR-23: Invoiced quantity unit of measure.
		if l.UnitCode == "" {
			r.addError("BR-23", field+".UnitCode", "Invoice line shall have a unit of measure code (BT-130)")
		}

		// BR-24: Each Invoice line shall have a net amount.
		// (net amount is always present as int64)

		// BR-25: Each Invoice line shall have an item name.
		if l.Item.Name == "" {
			r.addError("BR-25", field+".Item.Name", "Invoice line item shall have a name (BT-153)")
		}

		// BR-26: Each Invoice line shall have a net price.
		// Net price 0 could be valid (free item).

		// BR-27: Invoice line net price shall not be negative.
		if l.Price.NetPrice < 0 {
			r.addError("BR-27", field+".Price.NetPrice", "Invoice line net price shall not be negative (BT-146)")
		}

		// BR-28: Item gross price shall not be negative.
		if l.Price.GrossPrice < 0 {
			r.addError("BR-28", field+".Price.GrossPrice", "Item gross price shall not be negative (BT-148)")
		}

		// BR-CO-04: Each line shall have a VAT category code.
		if !ValidTaxCategoryCodes[l.Tax.CategoryCode] {
			r.addError("BR-CO-04", field+".Tax.CategoryCode",
				fmt.Sprintf("Invoice line VAT category code '%s' is not valid", l.Tax.CategoryCode))
		}

		// Validate line allowances/charges.
		for j, a := range l.Allowances {
			af := fmt.Sprintf("%s.Allowances[%d]", field, j)
			if a.Amount < 0 {
				r.addError("BR-41", af+".Amount", "Line allowance amount shall not be negative")
			}
		}
		for j, c := range l.Charges {
			cf := fmt.Sprintf("%s.Charges[%d]", field, j)
			if c.Amount < 0 {
				r.addError("BR-43", cf+".Amount", "Line charge amount shall not be negative")
			}
		}
	}
}

func validatePayment(inv *Invoice, r *ValidationResult) {
	if inv.PaymentInstructions == nil {
		return
	}

	pi := inv.PaymentInstructions

	// BR-49: Payment means type code is mandatory.
	if pi.TypeCode == "" {
		r.addError("BR-49", "PaymentInstructions.TypeCode", "Payment means type code is mandatory (BT-81)")
	}

	// BR-61: If payment means is credit transfer, IBAN must be provided.
	if pi.TypeCode == PaymentSEPACreditTrans || pi.TypeCode == PaymentCreditTransfer {
		if len(pi.CreditTransfers) == 0 {
			r.addError("BR-61", "PaymentInstructions.CreditTransfers",
				"Credit transfer payment means requires at least one payment account (BG-17)")
		}
		for i, ct := range pi.CreditTransfers {
			if ct.AccountID == "" {
				r.addError("BR-50", fmt.Sprintf("PaymentInstructions.CreditTransfers[%d].AccountID", i),
					"Payment account identifier (IBAN) is mandatory for credit transfer (BT-84)")
			}
		}
	}

	// BR-51: SEPA direct debit requires mandate reference.
	if pi.TypeCode == PaymentSEPADirectDebit {
		if pi.DirectDebit == nil || pi.DirectDebit.MandateReference == "" {
			r.addError("BR-51", "PaymentInstructions.DirectDebit.MandateReference",
				"SEPA direct debit requires a mandate reference identifier (BT-89)")
		}
	}
}

func validateAllowancesCharges(inv *Invoice, r *ValidationResult) {
	for i, a := range inv.Allowances {
		field := fmt.Sprintf("Allowances[%d]", i)

		// BR-31: Allowance amount is mandatory.
		if a.Amount < 0 {
			r.addError("BR-31", field+".Amount", "Document level allowance amount shall not be negative (BT-92)")
		}

		// BR-32: Allowance VAT category code is mandatory.
		if !ValidTaxCategoryCodes[a.TaxCategoryCode] {
			r.addError("BR-32", field+".TaxCategoryCode",
				fmt.Sprintf("Document level allowance VAT category code '%s' is not valid", a.TaxCategoryCode))
		}

		// BR-33: Allowance reason or reason code is mandatory.
		if a.Reason == "" && a.ReasonCode == "" {
			r.addError("BR-33", field, "Document level allowance must have a reason (BT-97) or reason code (BT-98)")
		}
	}

	for i, c := range inv.Charges {
		field := fmt.Sprintf("Charges[%d]", i)

		// BR-36: Charge amount is mandatory.
		if c.Amount < 0 {
			r.addError("BR-36", field+".Amount", "Document level charge amount shall not be negative (BT-99)")
		}

		// BR-37: Charge VAT category code is mandatory.
		if !ValidTaxCategoryCodes[c.TaxCategoryCode] {
			r.addError("BR-37", field+".TaxCategoryCode",
				fmt.Sprintf("Document level charge VAT category code '%s' is not valid", c.TaxCategoryCode))
		}

		// BR-38: Charge reason or reason code is mandatory.
		if c.Reason == "" && c.ReasonCode == "" {
			r.addError("BR-38", field, "Document level charge must have a reason (BT-104) or reason code (BT-105)")
		}
	}
}

// validateFrenchRules applies France-specific validation rules (BR-FR-*).
func validateFrenchRules(inv *Invoice, r *ValidationResult) {
	isFrenchInvoice := inv.Seller.Address.CountryCode == CountryFR ||
		inv.Buyer.Address.CountryCode == CountryFR

	if !isFrenchInvoice {
		return
	}

	// BR-FR-01: French sellers must have a SIRET or SIREN.
	if inv.Seller.Address.CountryCode == CountryFR {
		hasSIREN := false
		for _, id := range inv.Seller.Identifiers {
			if id.SchemeID == "0002" || id.SchemeID == "0009" {
				hasSIREN = true
				break
			}
		}
		if inv.Seller.LegalRegistrationID != "" {
			hasSIREN = true
		}
		if !hasSIREN {
			r.addError("BR-FR-01", "Seller",
				"French seller must have a SIREN/SIRET identifier (BT-30 with scheme 0002 or 0009)")
		}
	}

	// BR-FR-02: French VAT identifier format validation (FRxx + 9 digits).
	if inv.Seller.VATIdentifier != "" && strings.HasPrefix(inv.Seller.VATIdentifier, "FR") {
		if !frVATRegex.MatchString(inv.Seller.VATIdentifier) {
			r.addError("BR-FR-02", "Seller.VATIdentifier",
				fmt.Sprintf("French VAT identifier '%s' does not match format FRxx999999999", inv.Seller.VATIdentifier))
		}
	}

	// BR-FR-03: French invoices should use standard French VAT rates.
	for i, tb := range inv.TaxBreakdown {
		if tb.CategoryCode == TaxStandardRate {
			if !isValidFrenchVATRate(tb.Rate) {
				r.addError("BR-FR-03", fmt.Sprintf("TaxBreakdown[%d].Rate", i),
					fmt.Sprintf("VAT rate %d basis points is not a standard French rate (20%%, 10%%, 5.5%%, 2.1%%)", tb.Rate))
			}
		}
	}
}

var frVATRegex = regexp.MustCompile(`^FR[0-9A-Z]{2}\d{9}$`)

func isValidFrenchVATRate(basisPoints int) bool {
	switch basisPoints {
	case FRVATNormal, FRVATIntermediate, FRVATReduced, FRVATSuperReduced:
		return true
	default:
		return false
	}
}

func isValidCurrencyCode(code string) bool {
	if len(code) != 3 {
		return false
	}
	for _, c := range code {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}
