package transaction_requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type Filters struct {
	Statuses string `json:"statuses,omitempty"`
	Offers   string `json:"offers,omitempty"`
}

type GetTransactionsQueryRequest struct {
	Page          string `form:"page" json:"page,omitempty"`
	PerPage       string `form:"perPage" json:"perPage,omitempty"`
	SortField     string `form:"sortField" json:"sortField,omitempty"`
	SortDirection string `form:"sortDirection" json:"sortDirection,omitempty"`
	FieldsType    string `form:"fieldsType" json:"fieldsType,omitempty"`
	Lang          string `form:"lang" json:"lang,omitempty"`
}

type GetTransactionsPayloadRequest struct {
	RangeFrom string   `json:"rangeFrom,omitempty"`
	RangeTo   string   `json:"rangeTo,omitempty"`
	Columns   string   `json:"columns,omitempty"`
	Filters   *Filters `json:"filters,omitempty"`
}

func (request *GetTransactionsQueryRequest) ValidateQueryRequest() error {
	return validation.ValidateStruct(request)
}

func (request *GetTransactionsPayloadRequest) ValidatePayloadRequest() error {
	return validation.ValidateStruct(request)
}

func (request *GetTransactionsQueryRequest) SetDefaultValues() {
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
