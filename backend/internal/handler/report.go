package handler

import (
	"net/http"

	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/pkg/report"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ReportHandler struct {
	keywordRepo    *repository.KeywordRepository
	pdfGenerator   *report.PDFGenerator
	excelGenerator *report.ExcelGenerator
}

func NewReportHandler(keywordRepo *repository.KeywordRepository) *ReportHandler {
	return &ReportHandler{
		keywordRepo:    keywordRepo,
		pdfGenerator:   report.NewPDFGenerator(),
		excelGenerator: report.NewExcelGenerator(),
	}
}

func (h *ReportHandler) GeneratePDF(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	keywordID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid keyword ID"})
		return
	}

	keyword, err := h.keywordRepo.GetByID(c.Request.Context(), keywordID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if keyword == nil || keyword.UserID != userID {
		c.JSON(http.StatusNotFound, gin.H{"error": "Keyword not found"})
		return
	}

	rankings, err := h.keywordRepo.GetRankingsByKeywordID(c.Request.Context(), keywordID, 1000)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	pdf, err := h.pdfGenerator.GenerateKeywordReport(keyword, rankings)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=\"keyword-report.pdf\"")
	c.Data(http.StatusOK, "application/pdf", pdf)
}

func (h *ReportHandler) GenerateExcel(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	keywordID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid keyword ID"})
		return
	}

	keyword, err := h.keywordRepo.GetByID(c.Request.Context(), keywordID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if keyword == nil || keyword.UserID != userID {
		c.JSON(http.StatusNotFound, gin.H{"error": "Keyword not found"})
		return
	}

	rankings, err := h.keywordRepo.GetRankingsByKeywordID(c.Request.Context(), keywordID, 1000)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	excel, err := h.excelGenerator.GenerateKeywordReport(keyword, rankings)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=\"keyword-report.xlsx\"")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", excel)
}
