package invoice

import (
	"fmt"
	"net/http"

	"github.com/siro-cc/gin-boilerplate/models"
	"github.com/gin-gonic/gin"
)

// InvoiceController ...
type InvoiceController struct{}

// ItemView holds pre-formatted values for the HTML template.
type ItemView struct {
	Description string
	Quantity    int
	UnitPrice   string
	LineTotal   string
}

// Preview Invoice godoc
// @Summary Preview Invoice as HTML
// @Schemes
// @Description Returns an HTML preview of a sample invoice
// @Tags Invoice
// @Produce html
// @Success 200 {string} string "HTML page"
// @Router /invoice [GET]
func (ctrl InvoiceController) Preview(c *gin.Context) {
	inv := SampleInvoice()

	var items []ItemView
	for _, item := range inv.Items {
		items = append(items, ItemView{
			Description: item.Description,
			Quantity:    item.Quantity,
			UnitPrice:   fmt.Sprintf("%.2f", item.UnitPrice),
			LineTotal:   fmt.Sprintf("%.2f", float64(item.Quantity)*item.UnitPrice),
		})
	}

	// Requires template "invoice.html" loaded by the HTTP server bootstrap.
	c.HTML(http.StatusOK, "invoice.html", gin.H{
		"invoice": inv,
		"items":   items,
		"total":   fmt.Sprintf("%.2f", inv.Total()),
	})
}

// Download Invoice godoc
// @Summary Download Invoice as PDF
// @Schemes
// @Description Generates and downloads a sample invoice as PDF
// @Tags Invoice
// @Produce application/pdf
// @Success 200 {file} binary "PDF file"
// @Failure 500 {object} models.ErrorResponse
// @Router /invoice/download [GET]
func (ctrl InvoiceController) Download(c *gin.Context) {
	inv := SampleInvoice()

	pdfBytes, err := GeneratePDF(inv)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, models.ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Could not generate PDF",
		})
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.pdf"`, inv.Number))
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}
