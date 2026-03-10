package report

import (
	"bytes"
	"fmt"
	"time"

	"keyword-rank-tracker/internal/domain"

	"github.com/jung-kurt/gofpdf"
)

// PDFGenerator generates PDF reports
type PDFGenerator struct{}

// NewPDFGenerator creates a new PDF generator
func NewPDFGenerator() *PDFGenerator {
	return &PDFGenerator{}
}

// GenerateKeywordReport generates a PDF report for a keyword
func (g *PDFGenerator) GenerateKeywordReport(keyword *domain.Keyword, rankings []domain.Ranking) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Title
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(0, 10, "Keyword Rank Tracker Report")
	pdf.Ln(15)

	// Keyword Info
	pdf.SetFont("Arial", "B", 12)
	pdf.Cell(0, 10, fmt.Sprintf("Keyword: %s", keyword.Keyword))
	pdf.Ln(8)
	pdf.SetFont("Arial", "", 10)
	pdf.Cell(0, 8, fmt.Sprintf("Target Position: #%d", keyword.TargetPosition))
	pdf.Ln(6)
	pdf.Cell(0, 8, fmt.Sprintf("Status: %s", getStatusText(keyword.IsActive)))
	pdf.Ln(6)
	if keyword.SearchVolume != nil {
		pdf.Cell(0, 8, fmt.Sprintf("Monthly Search Volume: %d", *keyword.SearchVolume))
		pdf.Ln(6)
	}
	pdf.Ln(10)

	// Rankings Table Header
	pdf.SetFont("Arial", "B", 11)
	pdf.SetFillColor(240, 240, 240)
	pdf.CellFormat(40, 10, "Date", "1", 0, "C", true, 0, "")
	pdf.CellFormat(35, 10, "Engine", "1", 0, "C", true, 0, "")
	pdf.CellFormat(30, 10, "Position", "1", 0, "C", true, 0, "")
	pdf.CellFormat(85, 10, "Page", "1", 1, "C", true, 0, "")

	// Rankings Data
	pdf.SetFont("Arial", "", 9)
	for i, ranking := range rankings {
		if i%2 == 0 {
			pdf.SetFillColor(250, 250, 250)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}

		date := ranking.CheckedAt.Format("2006-01-02")
		position := fmt.Sprintf("#%d", ranking.Position)
		pageTitle := ""
		if ranking.PageTitle != nil {
			pageTitle = *ranking.PageTitle
			if len(pageTitle) > 40 {
				pageTitle = pageTitle[:37] + "..."
			}
		}

		pdf.CellFormat(40, 8, date, "1", 0, "C", true, 0, "")
		pdf.CellFormat(35, 8, ranking.SearchEngine, "1", 0, "C", true, 0, "")
		pdf.CellFormat(30, 8, position, "1", 0, "C", true, 0, "")
		pdf.CellFormat(85, 8, pageTitle, "1", 1, "L", true, 0, "")
	}

	// Footer
	pdf.Ln(10)
	pdf.SetFont("Arial", "I", 8)
	pdf.Cell(0, 10, fmt.Sprintf("Generated on %s", time.Now().Format("2006-01-02 15:04:05")))

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %v", err)
	}

	return buf.Bytes(), nil
}

func getStatusText(isActive bool) string {
	if isActive {
		return "Active"
	}
	return "Inactive"
}
