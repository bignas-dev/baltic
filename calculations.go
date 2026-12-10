package main

import (
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// FuelType and ClientType are the normalised values used everywhere in the
// program. Raw JSON text is trimmed and upper-cased before it gets here.
type (
	FuelType   string
	ClientType string
)

const (
	Gasoline FuelType = "GASOLINE"
	Diesel   FuelType = "DIESEL"
	LPG      FuelType = "LPG"

	ClientPrivate ClientType = "PRIVATE"
	ClientExempt  ClientType = "EXEMPT"
)

// All business rules live here, away from file reading and console input.
var (
	// Volume discounts (strictly greater than the threshold).
	highVolumeThreshold = mustDecimal("20000")
	lowVolumeThreshold  = mustDecimal("5000")
	highVolumeDiscount  = mustDecimal("0.10")
	lowVolumeDiscount   = mustDecimal("0.05")

	// Logistics.
	deliveryPricePerKm = mustDecimal("1.80")
	smallLoadThreshold = mustDecimal("1000")
	smallLoadFee       = mustDecimal("150.00")

	// Excise per litre.
	gasolineExciseRate = mustDecimal("0.47")
	dieselExciseRate   = mustDecimal("0.33")
	lpgExciseRate      = mustDecimal("0.18")

	// VAT for PRIVATE clients. EXEMPT always pays 0%.
	oldPrivateVATRate = mustDecimal("0.21")
	newPrivateVATRate = mustDecimal("0.23")
	vatRateChangeDate = mustDate("2024-01-01")
)

var (
	one     = decimal.NewFromInt(1)
	hundred = decimal.NewFromInt(100)
)

var baseExciseByFuel = map[FuelType]decimal.Decimal{
	Gasoline: gasolineExciseRate,
	Diesel:   dieselExciseRate,
	LPG:      lpgExciseRate,
}

// PricingRules holds the rates that can be overridden in Task 2.
type PricingRules struct {
	privateVATBefore decimal.Decimal
	privateVATAfter  decimal.Decimal
	vatChangeDate    time.Time
	excise           map[FuelType]decimal.Decimal
}

func defaultRules() PricingRules {
	return PricingRules{
		privateVATBefore: oldPrivateVATRate,
		privateVATAfter:  newPrivateVATRate,
		vatChangeDate:    vatRateChangeDate,
		excise:           baseExciseByFuel,
	}
}

func (r *PricingRules) setVAT(rate decimal.Decimal) {
	r.privateVATBefore = rate
	r.privateVATAfter = rate
}

func (r *PricingRules) setGasolineExcise(rate decimal.Decimal) {
	excise := make(map[FuelType]decimal.Decimal, len(r.excise))
	for fuel, value := range r.excise {
		excise[fuel] = value
	}
	excise[Gasoline] = rate
	r.excise = excise
}

func (r *PricingRules) getVAT(client ClientType, date time.Time) decimal.Decimal {
	if client == ClientExempt {
		return decimal.Zero
	}
	if date.Before(r.vatChangeDate) {
		return r.privateVATBefore
	}
	return r.privateVATAfter
}

// parseDecimal parses a plain decimal number exactly.
func parseDecimal(text string) (decimal.Decimal, bool) {
	text = strings.TrimSpace(text)
	value, err := decimal.NewFromString(text)
	if err != nil {
		return decimal.Decimal{}, false
	}
	return value, true
}

// parseDate accepts exactly YYYY-MM-DD and DD/MM/YYYY and rejects impossible
func parseDate(text string) (time.Time, bool) {
	for _, layout := range []string{"2006-01-02", "02/01/2006"} {
		if value, err := time.Parse(layout, text); err == nil {
			return value, true
		}
	}
	return time.Time{}, false
}

func mustDecimal(text string) decimal.Decimal {
	value, ok := parseDecimal(text)
	if !ok {
		panic("invalid decimal constant: " + text)
	}
	return value
}

func mustDate(text string) time.Time {
	value, ok := parseDate(text)
	if !ok {
		panic("invalid date constant: " + text)
	}
	return value
}

type PricingResult struct {
	NetFuelPrice  decimal.Decimal
	LogisticsCost decimal.Decimal
	Excise        decimal.Decimal
	VAT           decimal.Decimal
	TotalTax      decimal.Decimal
	GrandTotal    decimal.Decimal
}

// calculateDelivery is the single entry point for the pricing rules. It needs
// no files and no console, so it can be tested on its own.
func calculateDelivery(volume, distance, basePrice decimal.Decimal, fuel FuelType, client ClientType, date time.Time, rules PricingRules) PricingResult {
	discount := discountRate(volume)

	// 1. Net Fuel Price: volume * basePrice * (1 - discount), rounded once.
	factor := one.Sub(discount)
	net := roundMoney(volume.Mul(basePrice).Mul(factor))

	// 2. Logistics Cost: distance * price per km, plus the small load fee.
	logistics := roundMoney(distance.Mul(deliveryPricePerKm))
	if volume.LessThan(smallLoadThreshold) {
		logistics = logistics.Add(smallLoadFee)
	}

	// 3. Excise.
	excise := roundMoney(volume.Mul(rules.excise[fuel]))

	// 4. VAT on the rounded net, logistics and excise amounts.
	taxable := net.Add(logistics).Add(excise)
	vat := roundMoney(taxable.Mul(rules.getVAT(client, date)))

	// 5. TotalTax and 6. GrandTotal.
	totalTax := excise.Add(vat)
	grandTotal := net.Add(logistics).Add(totalTax)

	return PricingResult{
		NetFuelPrice:  net,
		LogisticsCost: logistics,
		Excise:        excise,
		VAT:           vat,
		TotalTax:      totalTax,
		GrandTotal:    grandTotal,
	}
}

func discountRate(volume decimal.Decimal) decimal.Decimal {
	if volume.GreaterThan(highVolumeThreshold) {
		return highVolumeDiscount
	}
	if volume.GreaterThan(lowVolumeThreshold) {
		return lowVolumeDiscount
	}
	return decimal.Zero
}

func roundMoney(value decimal.Decimal) decimal.Decimal {
	return value.Round(2)
}

func formatMoney(value decimal.Decimal) string {
	return value.StringFixed(2)
}
