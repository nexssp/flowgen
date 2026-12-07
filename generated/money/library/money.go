package library

import (
	"errors"
	"fmt"

	"github.com/shopspring/decimal"
)

var ErrInvalidInput = errors.New("invalid money input")

type OrderLine struct {
	Description string `json:"description"`
	UnitPrice   string `json:"unit_price"`
	Quantity    int64  `json:"quantity"`
	VATPercent  string `json:"vat_percent"`
}

type CalculateLineRequest struct {
	Description string `json:"description"`
	UnitPrice   string `json:"unit_price"`
	Quantity    int64  `json:"quantity"`
	VATPercent  string `json:"vat_percent"`
}

type LineAmounts struct {
	Description string `json:"description"`
	Net         string `json:"net"`
	VAT         string `json:"vat"`
	Gross       string `json:"gross"`
}

// CalculateLine calculates one VAT-inclusive report row using exact decimals.
// Net and VAT are each rounded to two places before gross is calculated.
func CalculateLine(request CalculateLineRequest) (LineAmounts, error) {
	if request.Quantity <= 0 {
		return LineAmounts{}, fmt.Errorf("%w: quantity must be greater than zero", ErrInvalidInput)
	}

	unitPrice, err := parseNonNegative("unit_price", request.UnitPrice)
	if err != nil {
		return LineAmounts{}, err
	}
	vatPercent, err := parseNonNegative("vat_percent", request.VATPercent)
	if err != nil {
		return LineAmounts{}, err
	}
	if vatPercent.GreaterThan(decimal.NewFromInt(100)) {
		return LineAmounts{}, fmt.Errorf("%w: vat_percent must not exceed 100", ErrInvalidInput)
	}

	net := unitPrice.Mul(decimal.NewFromInt(request.Quantity)).Round(2)
	vat := net.Mul(vatPercent).DivRound(decimal.NewFromInt(100), 2)
	gross := net.Add(vat)

	return LineAmounts{
		Description: request.Description,
		Net:         net.StringFixed(2),
		VAT:         vat.StringFixed(2),
		Gross:       gross.StringFixed(2),
	}, nil
}

type BuildOrderReportRequest struct {
	Lines []OrderLine `json:"lines"`
}

type OrderReport struct {
	Lines []LineAmounts `json:"lines"`
	Net   string        `json:"net"`
	VAT   string        `json:"vat"`
	Gross string        `json:"gross"`
}

// BuildOrderReport computes each line and sums the rounded amounts exactly.
func BuildOrderReport(request BuildOrderReportRequest) (OrderReport, error) {
	if len(request.Lines) == 0 {
		return OrderReport{}, fmt.Errorf("%w: at least one line is required", ErrInvalidInput)
	}

	lines := make([]LineAmounts, 0, len(request.Lines))
	for index, line := range request.Lines {
		amounts, err := CalculateLine(CalculateLineRequest{
			Description: line.Description,
			UnitPrice:   line.UnitPrice,
			Quantity:    line.Quantity,
			VATPercent:  line.VATPercent,
		})
		if err != nil {
			return OrderReport{}, fmt.Errorf("line %d: %w", index+1, err)
		}
		lines = append(lines, amounts)
	}

	totals, err := SumLines(SumLinesRequest{Lines: lines})
	if err != nil {
		return OrderReport{}, err
	}
	return OrderReport{Lines: lines, Net: totals.Net, VAT: totals.VAT, Gross: totals.Gross}, nil
}

type SumLinesRequest struct {
	Lines []LineAmounts `json:"lines"`
}

type SumLinesResponse struct {
	Net   string `json:"net"`
	VAT   string `json:"vat"`
	Gross string `json:"gross"`
}

// SumLines totals already-rounded line amounts without converting them to floats.
func SumLines(request SumLinesRequest) (SumLinesResponse, error) {
	if len(request.Lines) == 0 {
		return SumLinesResponse{}, fmt.Errorf("%w: at least one line is required", ErrInvalidInput)
	}

	netTotal := decimal.Zero
	vatTotal := decimal.Zero
	grossTotal := decimal.Zero
	for index, line := range request.Lines {
		label := fmt.Sprintf("lines[%d]", index)
		net, err := parseNonNegative(label+".net", line.Net)
		if err != nil {
			return SumLinesResponse{}, err
		}
		vat, err := parseNonNegative(label+".vat", line.VAT)
		if err != nil {
			return SumLinesResponse{}, err
		}
		gross, err := parseNonNegative(label+".gross", line.Gross)
		if err != nil {
			return SumLinesResponse{}, err
		}
		netTotal = netTotal.Add(net)
		vatTotal = vatTotal.Add(vat)
		grossTotal = grossTotal.Add(gross)
	}

	return SumLinesResponse{
		Net:   netTotal.StringFixed(2),
		VAT:   vatTotal.StringFixed(2),
		Gross: grossTotal.StringFixed(2),
	}, nil
}

func parseNonNegative(field, raw string) (decimal.Decimal, error) {
	value, err := decimal.NewFromString(raw)
	if err != nil {
		return decimal.Zero, fmt.Errorf("%w: %s must be a decimal: %v", ErrInvalidInput, field, err)
	}
	if value.IsNegative() {
		return decimal.Zero, fmt.Errorf("%w: %s must not be negative", ErrInvalidInput, field)
	}
	return value, nil
}
