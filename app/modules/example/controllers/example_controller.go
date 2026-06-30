package controllers

import (
	"go-base-api/app/modules/example/services"
)

type ExampleController struct {
	ExampleService *services.ExampleService
}

// NewExampleController initializes a new ExampleController.
func NewExampleController(exampleService *services.ExampleService) *ExampleController {
	return &ExampleController{
		ExampleService: exampleService,
	}
}
