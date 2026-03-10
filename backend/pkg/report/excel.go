package report

import (
	"bytes"
	"fmt"

	"keyword-rank-tracker/internal/domain"

	"github.com/xuri/excelize/v2"
)

// ExcelGenerator generates Excel reports
type ExcelGenerator struct{}

// NewExcelGenerator creates a new Excel generator
func NewExcelGenerator() *ExcelGenerator {
	return &ExcelGenerator{}
}

// GenerateKeywordReport generates an Excel report for a keyword
func (g *ExcelGenerator) GenerateKeywordReport(keyword *domain.Keyword, rankings []domain.Ranking) ([]byte, error) {
	f := excelize.NewFile()

	// Create a new sheet
	sheetName := "Keyword Report"
	f.SetSheetName("Sheet1", sheetName)

	// Title
	f.SetCellValue(sheetName, "A1", "Keyword Rank Tracker Report")
	f.MergeCell(sheetName, "A1", "D1")
	f.SetCellStyle(sheetName, "A1", "D1", getTitleStyle(f))

	// Keyword Info
	f.SetCellValue(sheetName, "A3", "Keyword:")
	f.SetCellValue(sheetName, "B3", keyword.Keyword)
	f.SetCellValue(sheetName, "A4", "Target Position:")
	f.SetCellValue(sheetName, "B4", fmt.Sprintf("#%d", keyword.TargetPosition))
	f.SetCellValue(sheetName, "A5", "Status:")
	statusText := "Inactive"
	if keyword.IsActive {
		statusText = "Active"
	}
	f.SetCellValue(sheetName, "B5", statusText)
	if keyword.SearchVolume != nil {
		f.SetCellValue(sheetName, "A6", "Monthly Search Volume:")
		f.SetCellValue(sheetName, "B6", *keyword.SearchVolume)
	}

	// Headers
	row := 8
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Date")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), "Search Engine")
	f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), "Position")
	f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), "Page Title")
	f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), "Page URL")

	// Apply header style
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row), getHeaderStyle(f))

	// Data rows
	for i, ranking := range rankings {
		row = 9 + i
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), ranking.CheckedAt.Format("2006-01-02 15:04:05"))
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), ranking.SearchEngine)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), ranking.Position)
		if ranking.PageTitle != nil {
			f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), *ranking.PageTitle)
		}
		if ranking.PageURL != nil {
			f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), *ranking.PageURL)
		}
	}

	// Auto-adjust column widths
	f.SetColWidth(sheetName, "A", "A", 20)
	f.SetColWidth(sheetName, "B", "B", 15)
	f.SetColWidth(sheetName, "C", "C", 10)
	f.SetColWidth(sheetName, "D", "D", 50)
	f.SetColWidth(sheetName, "E", "E", 60)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("failed to generate Excel: %v", err)
	}

	return buf.Bytes(), nil
}

func getTitleStyle(f *excelize.File) int {
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  16,
			Color: "FFFFFF",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"4472C4"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
		},
	})
	return style
}

func getHeaderStyle(f *excelize.File) int {
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Color: "FFFFFF",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"4472C4"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
		},
	})
	return style
}
