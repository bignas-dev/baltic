package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

const (
	errMissingField  = "MISSING_FIELD"
	errUnknownType   = "UNKNOWN_TYPE"
	errUnknownClient = "UNKNOWN_CLIENT"
	errInvalidDate   = "INVALID_DATE"
	errInvalidValue  = "INVALID_VALUE"
	errDuplicateID   = "DUPLICATE_ID"
)

// rawShipment is the JSON shape before validation.
type rawShipment map[string]json.RawMessage

// ValidShipment is a shipment that passed every check.
type ValidShipment struct {
	ID        string
	Fuel      FuelType
	Client    ClientType
	Date      time.Time
	Volume    decimal.Decimal
	Distance  decimal.Decimal
	BasePrice decimal.Decimal
}

// RejectedShipment is a shipment which failed
type RejectedShipment struct {
	ID    string
	Error string
}

func readRawShipments(data []byte) ([]rawShipment, error) {
	var elements []json.RawMessage
	if err := json.Unmarshal(data, &elements); err != nil {
		return nil, err
	}

	records := make([]rawShipment, 0, len(elements))
	for _, element := range elements {
		var record rawShipment
		if err := json.Unmarshal(element, &record); err != nil {
			// An entry that is not a JSON object has no usable fields.
			record = nil
		}
		records = append(records, record)
	}
	return records, nil
}

// validateShipments checks every record in file order
func validateShipments(records []rawShipment) ([]ValidShipment, []RejectedShipment) {
	valid := make([]ValidShipment, 0)
	rejected := make([]RejectedShipment, 0)
	seenIDs := make(map[string]bool)

	for _, record := range records {
		id, hasID := shipmentID(record)
		if !hasID {
			rejected = append(rejected, RejectedShipment{Error: errMissingField})
			continue
		}
		if seenIDs[id] {
			rejected = append(rejected, RejectedShipment{ID: id, Error: errDuplicateID})
			continue
		}
		seenIDs[id] = true

		shipment, code := validateShipment(record)
		if code != "" {
			rejected = append(rejected, RejectedShipment{ID: id, Error: code})
			continue
		}
		shipment.ID = id
		valid = append(valid, shipment)
	}
	return valid, rejected
}

// shipmentID returns the exact id text and a boolean to notify of success/fail
func shipmentID(record rawShipment) (string, bool) {
	raw, present := getNonNullField(record, "id")
	if !present {
		return "", false
	}
	text, ok := parseString(raw)
	if !ok {
		return "", false
	}
	return text, true
}

// validateShipment returns validShipment struct or errorCode
func validateShipment(record rawShipment) (shipment ValidShipment, errorCode string) {
	typeRaw, typePresent := getNonNullField(record, "type")
	clientRaw, clientPresent := getNonNullField(record, "client")
	dateRaw, datePresent := getNonNullField(record, "date")
	volumeRaw, volumePresent := getNonNullField(record, "volume")
	distanceRaw, distancePresent := getNonNullField(record, "distance")
	basePriceRaw, basePricePresent := getNonNullField(record, "basePrice")

	if !typePresent || !clientPresent || !datePresent ||
		!volumePresent || !distancePresent || !basePricePresent {
		return ValidShipment{}, errMissingField
	}

	typeText, ok := parseString(typeRaw)
	if !ok {
		return ValidShipment{}, errUnknownType
	}
	fuel, ok := parseFuelType(typeText)
	if !ok {
		return ValidShipment{}, errUnknownType
	}

	clientText, ok := parseString(clientRaw)
	if !ok {
		return ValidShipment{}, errUnknownClient
	}
	client, ok := parseClientType(clientText)
	if !ok {
		return ValidShipment{}, errUnknownClient
	}

	dateText, ok := parseString(dateRaw)
	if !ok {
		return ValidShipment{}, errInvalidDate
	}
	date, ok := parseDate(dateText)
	if !ok {
		return ValidShipment{}, errInvalidDate
	}

	volume, ok := parseNumber(volumeRaw)
	if !ok {
		return ValidShipment{}, errInvalidValue
	}
	distance, ok := parseNumber(distanceRaw)
	if !ok {
		return ValidShipment{}, errInvalidValue
	}
	basePrice, ok := parseNumber(basePriceRaw)
	if !ok {
		return ValidShipment{}, errInvalidValue
	}

	if volume.Sign() <= 0 || distance.Sign() < 0 || basePrice.Sign() < 0 {
		return ValidShipment{}, errInvalidValue
	}

	return ValidShipment{
		Fuel:      fuel,
		Client:    client,
		Date:      date,
		Volume:    volume,
		Distance:  distance,
		BasePrice: basePrice,
	}, ""
}

// getNonNullField returns the raw value when the key exists and is not JSON null.
func getNonNullField(record rawShipment, key string) (json.RawMessage, bool) {
	raw, present := record[key]
	if !present || strings.TrimSpace(string(raw)) == "null" {
		return nil, false
	}
	return raw, true
}

func parseString(raw json.RawMessage) (string, bool) {
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return "", false
	}
	return text, true
}

func parseNumber(raw json.RawMessage) (decimal.Decimal, bool) {
	return parseDecimal(string(raw))
}

func parseFuelType(text string) (FuelType, bool) {
	switch FuelType(strings.ToUpper(strings.TrimSpace(text))) {
	case Gasoline:
		return Gasoline, true
	case Diesel:
		return Diesel, true
	case LPG:
		return LPG, true
	}
	return "", false
}

func parseClientType(text string) (ClientType, bool) {
	switch ClientType(strings.ToUpper(strings.TrimSpace(text))) {
	case ClientPrivate:
		return ClientPrivate, true
	case ClientExempt:
		return ClientExempt, true
	}
	return "", false
}

// lineReader reads one answer per line from standard input.
type lineReader struct {
	scanner *bufio.Scanner
}

// askDecimal keeps asking until the answer is a number that is 0 or greater.
func (r *lineReader) askDecimal(prompt string) (decimal.Decimal, error) {
	for {
		fmt.Println(prompt)
		if !r.scanner.Scan() {
			fmt.Println()
			return decimal.Zero, r.scanner.Err()
		}
		value, ok := parseDecimal(r.scanner.Text())
		if ok && !value.IsNegative() {
			return value, nil
		}
		fmt.Println("Please enter a number greater or equal to 0")
	}
}

// askDate keeps asking until the answer is a valid date.
func (r *lineReader) askDate(prompt string, notBefore *time.Time) (time.Time, error) {
	for {
		fmt.Println(prompt)
		if !r.scanner.Scan() {
			fmt.Println()
			return time.Time{}, r.scanner.Err()
		}
		value, ok := parseDate(r.scanner.Text())
		if !ok {
			fmt.Println("Please enter a valid date as YYYY-MM-DD or DD/MM/YYYY.")
			continue
		}
		if notBefore != nil && value.Before(*notBefore) {
			fmt.Println("The end date must not be before the start date.")
			continue
		}
		return value, nil
	}
}
