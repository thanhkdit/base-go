package controllers

import (
	"go-base-api/app/modules/product/services"
)

type ProductController struct {
	ProductService *services.ProductService
}

// NewProductController initializes a new ProductController.
func NewProductController(productService *services.ProductService) *ProductController {
	return &ProductController{
		ProductService: productService,
	}
}
