package requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type GetOfferTransactionsFilters struct {
	Statuses string `json:"statuses"`
	Offers   string `json:"offers"`
}

type GetOfferTransactionsQueryRequest struct {
	Page          string `form:"page" json:"page,omitempty"`
	PerPage       string `form:"perPage" json:"perPage,omitempty"`
	SortField     string `form:"sortField" json:"sortField,omitempty"`
	SortDirection string `form:"sortDirection" json:"sortDirection,omitempty"`
	FieldsType    string `form:"fieldsType" json:"fieldsType,omitempty"`
	Lang          string `form:"lang" json:"lang,omitempty"`
	FilterOffers  string `form:"filters[offers]" json:"-"`
}

type GetOfferTransactionsPayloadRequest struct {
	RangeFrom string                      `json:"rangeFrom,omitempty"`
	RangeTo   string                      `json:"rangeTo,omitempty"`
	Columns   string                      `json:"columns,omitempty"`
	Filters   GetOfferTransactionsFilters `json:"filters"`
}

func (request *GetOfferTransactionsQueryRequest) ValidateQueryRequest() error {
	return validation.ValidateStruct(request)
}

func (request *GetOfferTransactionsPayloadRequest) ValidatePayloadRequest() error {
	return validation.ValidateStruct(request)
}

func (request *GetOfferTransactionsQueryRequest) SetDefaultValues() {
	if request.Page == "" {
		request.Page = "1"
	}
	if request.PerPage == "" {
		request.PerPage = "25"
	}
	if request.SortField == "" {
		request.SortField = "added_timestamp"
	}
	if request.SortDirection == "" {
		request.SortDirection = "desc"
	}
}
