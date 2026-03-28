package server

import (
	"github.com/siro-cc/gin-boilerplate/invoice"
	"github.com/gin-gonic/gin"
)

func registerInvoiceRoutes(v1 *gin.RouterGroup) {
	inv := new(invoice.InvoiceController)
	v1.GET("/invoice", inv.Preview)
	v1.GET("/invoice/download", inv.Download)
}
