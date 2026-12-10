package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	if err := run(os.Stdin); err != nil {
		log.Fatal(err)
	}
}

// run does all the work, reading answers from the given reader. Keeping it
// separate from main lets the tests drive the whole program without a console.
func run(input io.Reader) error {
	shipments, err := os.ReadFile("shipments.json")
	if err != nil {
		return fmt.Errorf("cannot read shipments.json: %w", err)
	}
	records, err := readRawShipments(shipments)
	if err != nil {
		return fmt.Errorf("cannot parse shipments.json: %w", err)
	}

	valid, rejected := validateShipments(records)
	reader := &lineReader{scanner: bufio.NewScanner(input)}

	// Task 1: standard prices.
	standardRules := defaultRules()
	standardResults := make([]PricingResult, len(valid))
	for i, shipment := range valid {
		standardResults[i] = calculateDelivery(
			shipment.Volume, shipment.Distance, shipment.BasePrice,
			shipment.Fuel, shipment.Client, shipment.Date, standardRules,
		)
	}
	writePriceFile("task1.csv", valid, standardResults)

	// Task 2: custom VAT and gasoline excise.
	customVATPercent, err := reader.askDecimal("Enter custom VAT rate for Private clients (%): ")
	if err != nil {
		return fmt.Errorf("error reading customVATPercent value: %w", err)
	}
	customExcise, err := reader.askDecimal("Enter custom Excise rate for Gasoline: ")
	if err != nil {
		return fmt.Errorf("error reading customExcise value: %w", err)
	}
	customRules := defaultRules()
	customRules.setVAT(customVATPercent.Div(hundred))
	customRules.setGasolineExcise(customExcise)

	customResults := make([]PricingResult, len(valid))
	for i, shipment := range valid {
		customResults[i] = calculateDelivery(
			shipment.Volume, shipment.Distance, shipment.BasePrice,
			shipment.Fuel, shipment.Client, shipment.Date, customRules,
		)
	}
	writePriceFile("task2.csv", valid, customResults)

	// Bonus 1: date range over the Task 2 results.
	startDate, err := reader.askDate("Enter Start Date: ", nil)
	if err != nil {
		return fmt.Errorf("error reading startDate value: %w", err)
	}
	endDate, err := reader.askDate("Enter End Date: ", &startDate)
	if err != nil {
		return fmt.Errorf("error reading endDate value: %w", err)
	}
	writeBonus1(valid, customResults, startDate, endDate)

	return writeErrors(rejected)
}
