package billing_invoice_requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type GetBillingInvoiceRequest struct {
	Columns       string `form:"columns" json:"columns"`
	Page          string `form:"page" json:"page"`
	PerPage       string `form:"perPage" json:"perPage"`
	SortField     string `form:"sortField" json:"sortField"`
	SortDirection string `form:"sortDirection" json:"sortDirection"`
	RangeFrom     string `form:"rangeFrom" json:"rangeFrom"`
	RangeTo       string `form:"rangeTo" json:"rangeTo"`
	Statuses      string `form:"statuses" json:"statuses"`
}

func (request *GetBillingInvoiceRequest) ValidateRequest() error {
	return validation.ValidateStruct(request)
}

// SetDefaultValues Set default values
func (request *GetBillingInvoiceRequest) SetDefaultValues() {
	if request.Page == "" {
		request.Page = "1"
	}
	if request.PerPage == "" {
		request.PerPage = "25"
	}
	if request.SortField == "" {
		request.SortField = "invoice_number"
	}
	if request.SortDirection == "" {
		request.SortDirection = "desc"
	}
}
