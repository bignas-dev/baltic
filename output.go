package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

const (
	authorName = "Ignas_Meilus"
	outputDir  = "./output"

	priceHeader  = "ShipmentID,NetFuelPrice,LogisticsCost,TotalTax,GrandTotal"
	bonus1Header = "ShipmentCount,MostExpensiveID,TotalVAT"
	errorHeader  = "ShipmentID,ErrorCode"
)

func writeCSV(filename, header string, rows []string) error {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return err
	}

	file, err := os.Create(filepath.Join(outputDir, filename))
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	fmt.Fprintln(writer, authorName)
	fmt.Fprintln(writer, header)
	for _, row := range rows {
		fmt.Fprintln(writer, row)
	}
	return writer.Flush()
}

func priceRow(shipment ValidShipment, result PricingResult) string {
	return strings.Join([]string{
		shipment.ID,
		formatMoney(result.NetFuelPrice),
		formatMoney(result.LogisticsCost),
		formatMoney(result.TotalTax),
		formatMoney(result.GrandTotal),
	}, ",")
}

func errorRow(rejected RejectedShipment) string {
	return rejected.ID + "," + rejected.Error
}

func writePriceFile(filename string, valid []ValidShipment, results []PricingResult) {
	rows := make([]string, 0, len(valid))
	for i, shipment := range valid {
		rows = append(rows, priceRow(shipment, results[i]))
	}
	if err := writeCSV(filename, priceHeader, rows); err != nil {
		fmt.Fprintf(os.Stderr, "cannot write %s: %v\n", filename, err)
	}
}

func writeErrors(rejected []RejectedShipment) error {
	rows := make([]string, 0, len(rejected))
	for _, entry := range rejected {
		rows = append(rows, errorRow(entry))
	}
	return writeCSV("errors.csv", errorHeader, rows)
}

func writeBonus1(valid []ValidShipment, results []PricingResult, startDate, endDate time.Time) {
	count := 0
	totalVAT := decimal.Zero
	mostExpensiveID := "N/A"
	mostExpensive := decimal.Zero
	haveMostExpensive := false

	for i, shipment := range valid {
		if shipment.Date.Before(startDate) || shipment.Date.After(endDate) {
			continue
		}
		count++
		totalVAT = totalVAT.Add(results[i].VAT)
		if !haveMostExpensive || results[i].GrandTotal.GreaterThan(mostExpensive) {
			haveMostExpensive = true
			mostExpensive = results[i].GrandTotal
			mostExpensiveID = shipment.ID
		}
	}

	row := fmt.Sprintf("%d,%s,%s", count, mostExpensiveID, formatMoney(totalVAT))
	if err := writeCSV("bonus1.csv", bonus1Header, []string{row}); err != nil {
		fmt.Fprintf(os.Stderr, "cannot write bonus1.csv: %v\n", err)
	}
}
