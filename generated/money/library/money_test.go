package library

import (
	"errors"
	"testing"
)

func TestCalculateLineUsesExactDecimalRounding(t *testing.T) {
	got, err := CalculateLine(CalculateLineRequest{
		Description: "Pencils",
		UnitPrice:   "0.10",
		Quantity:    3,
		VATPercent:  "23",
	})
	if err != nil {
		t.Fatalf("CalculateLine() error = %v", err)
	}
	want := LineAmounts{Description: "Pencils", Net: "0.30", VAT: "0.07", Gross: "0.37"}
	if got != want {
		t.Fatalf("CalculateLine() = %#v, want %#v", got, want)
	}
}

func TestBuildOrderReport(t *testing.T) {
	got, err := BuildOrderReport(BuildOrderReportRequest{Lines: []OrderLine{
		{Description: "API plan", UnitPrice: "19.99", Quantity: 3, VATPercent: "23"},
		{Description: "Shipping", UnitPrice: "2.50", Quantity: 2, VATPercent: "8"},
	}})
	if err != nil {
		t.Fatalf("BuildOrderReport() error = %v", err)
	}
	wantLines := []LineAmounts{
		{Description: "API plan", Net: "59.97", VAT: "13.79", Gross: "73.76"},
		{Description: "Shipping", Net: "5.00", VAT: "0.40", Gross: "5.40"},
	}
	if len(got.Lines) != len(wantLines) {
		t.Fatalf("BuildOrderReport() returned %d lines, want %d", len(got.Lines), len(wantLines))
	}
	for i := range wantLines {
		if got.Lines[i] != wantLines[i] {
			t.Errorf("BuildOrderReport() line %d = %#v, want %#v", i, got.Lines[i], wantLines[i])
		}
	}
	if got.Net != "64.97" || got.VAT != "14.19" || got.Gross != "79.16" {
		t.Fatalf("BuildOrderReport() totals = (%s, %s, %s), want (64.97, 14.19, 79.16)", got.Net, got.VAT, got.Gross)
	}
}

func TestCalculateLineRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		request CalculateLineRequest
	}{
		{name: "invalid price", request: CalculateLineRequest{UnitPrice: "not-a-price", Quantity: 1, VATPercent: "23"}},
		{name: "negative VAT", request: CalculateLineRequest{UnitPrice: "1.00", Quantity: 1, VATPercent: "-1"}},
		{name: "zero quantity", request: CalculateLineRequest{UnitPrice: "1.00", Quantity: 0, VATPercent: "23"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := CalculateLine(test.request)
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("CalculateLine() error = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestBuildOrderReportRejectsEmptyOrder(t *testing.T) {
	_, err := BuildOrderReport(BuildOrderReportRequest{})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("BuildOrderReport() error = %v, want ErrInvalidInput", err)
	}
}
