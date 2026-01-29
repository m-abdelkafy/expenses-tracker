package csvimport

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

type CSVRow struct {
	Date        string
	Description string
	Amount      float64
	Category    string
}

type ParseError struct {
	Row     int    `json:"row"`
	Message string `json:"error"`
}

type ParseResult struct {
	ValidRows []CSVRow
	Errors    []ParseError
}

type Parser struct{}

func NewParser() *Parser {
	return &Parser{}
}

func (p *Parser) Parse(reader io.Reader) (*ParseResult, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true

	// Read header
	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	// Validate and map header columns
	colMap, err := p.mapColumns(header)
	if err != nil {
		return nil, err
	}

	result := &ParseResult{}
	rowNum := 1

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		rowNum++

		if err != nil {
			result.Errors = append(result.Errors, ParseError{
				Row:     rowNum,
				Message: fmt.Sprintf("Failed to read row: %v", err),
			})
			continue
		}

		row, parseErr := p.parseRow(record, rowNum, colMap)
		if parseErr != nil {
			result.Errors = append(result.Errors, *parseErr)
			continue
		}

		result.ValidRows = append(result.ValidRows, *row)
	}

	return result, nil
}

func (p *Parser) mapColumns(header []string) (map[string]int, error) {
	colMap := make(map[string]int)

	for i, col := range header {
		normalized := strings.ToLower(strings.TrimSpace(col))
		colMap[normalized] = i
	}

	// Handle column aliases
	aliases := map[string][]string{
		"description": {"notes", "memo", "payee", "merchant"},
		"category":    {"folder", "type"},
	}

	for canonical, alts := range aliases {
		if _, ok := colMap[canonical]; !ok {
			for _, alt := range alts {
				if idx, ok := colMap[alt]; ok {
					colMap[canonical] = idx
					break
				}
			}
		}
	}

	// Check required columns
	required := []string{"date", "amount"}
	for _, req := range required {
		if _, ok := colMap[req]; !ok {
			return nil, fmt.Errorf("missing required column: %s", req)
		}
	}

	// Description and category are optional - will use defaults if missing
	return colMap, nil
}

func (p *Parser) parseRow(record []string, rowNum int, colMap map[string]int) (*CSVRow, *ParseError) {
	if len(record) < 2 {
		return nil, &ParseError{Row: rowNum, Message: "Insufficient columns"}
	}

	// Parse date
	dateStr := strings.TrimSpace(record[colMap["date"]])
	date, err := p.parseDate(dateStr)
	if err != nil {
		return nil, &ParseError{Row: rowNum, Message: fmt.Sprintf("Invalid date: %s", dateStr)}
	}

	// Parse description (optional - use "Unknown" if missing)
	description := "Unknown"
	if idx, ok := colMap["description"]; ok && idx < len(record) {
		desc := strings.TrimSpace(record[idx])
		if desc != "" {
			description = desc
		}
	}

	// Parse amount
	amountStr := strings.TrimSpace(record[colMap["amount"]])
	amountStr = strings.ReplaceAll(amountStr, "$", "")
	amountStr = strings.ReplaceAll(amountStr, ",", "")
	amountStr = strings.ReplaceAll(amountStr, " ", "")
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		return nil, &ParseError{Row: rowNum, Message: fmt.Sprintf("Invalid amount: %s", record[colMap["amount"]])}
	}

	// Convert negative amounts to positive (expenses are often negative in bank exports)
	if amount < 0 {
		amount = -amount
	}

	if amount == 0 {
		return nil, &ParseError{Row: rowNum, Message: "Amount is zero"}
	}

	// Parse category (optional - use "Other" if missing)
	category := "Other"
	if idx, ok := colMap["category"]; ok && idx < len(record) {
		cat := strings.TrimSpace(record[idx])
		if cat != "" {
			category = cat
		}
	}

	return &CSVRow{
		Date:        date,
		Description: description,
		Amount:      amount,
		Category:    category,
	}, nil
}

func (p *Parser) parseDate(s string) (string, error) {
	// Handle ISO 8601 with timezone (e.g., "2025-03-20T23:59:00+0200")
	if strings.Contains(s, "T") {
		// Try RFC3339 and variations
		rfc3339Formats := []string{
			time.RFC3339,
			"2006-01-02T15:04:05-0700",
			"2006-01-02T15:04:05Z0700",
			"2006-01-02T15:04:05",
		}
		for _, format := range rfc3339Formats {
			if t, err := time.Parse(format, s); err == nil {
				return t.Format("2006-01-02"), nil
			}
		}
	}

	formats := []string{
		"2006-01-02",        // ISO format
		"01/02/2006",        // US format
		"02/01/2006",        // EU format
		"1/2/2006",          // US short
		"2/1/2006",          // EU short
		"Jan 2, 2006",       // Human readable
		"January 2, 2006",   // Full month
		"2006/01/02",        // Alternative ISO
		"02-01-2006",        // EU with dashes
		"01-02-2006",        // US with dashes
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return t.Format("2006-01-02"), nil
		}
	}

	return "", fmt.Errorf("unrecognized date format")
}
