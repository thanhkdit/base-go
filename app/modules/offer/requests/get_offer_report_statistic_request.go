package requests

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type GetAffiliateReportFilters struct {
	Offers string `json:"offers"`
}

type GetOfferReportStatisticQueryRequest struct {
	Page          string `form:"page" json:"page,omitempty"`
	PerPage       string `form:"perPage" json:"perPage,omitempty"`
	SortField     string `form:"sortField" json:"sortField,omitempty"`
	SortDirection string `form:"sortDirection" json:"sortDirection,omitempty"`
	FieldsType    string `form:"fieldsType" json:"fieldsType,omitempty"`
	Currency      string `form:"currency" json:"currency,omitempty"`
}

type GetAffiliateReportPayloadRequest struct {
	Breakdown  string                    `json:"breakdown,omitempty"`
	Breakdowns string                    `json:"breakdowns,omitempty"`
	RangeFrom  string                    `json:"rangeFrom,omitempty"`
	RangeTo    string                    `json:"rangeTo,omitempty"`
	Columns    string                    `json:"columns,omitempty"`
	Filters    GetAffiliateReportFilters `json:"filters"`
}

func (request *GetOfferReportStatisticQueryRequest) ValidateQueryRequest() error {
	return validation.ValidateStruct(request)
}

func (request *GetAffiliateReportPayloadRequest) ValidatePayloadRequest() error {
	return validation.ValidateStruct(request)
}

func (request *GetOfferReportStatisticQueryRequest) SetDefaultValues() {
	if request.Page == "" {
		request.Page = "1"
	}
	if request.PerPage == "" {
		request.PerPage = "25"
	}
	if request.SortField == "" {
		request.SortField = "day"
	}
	if request.SortDirection == "" {
		request.SortDirection = "desc"
	}
	if request.FieldsType == "" {
		request.FieldsType = "object"
	}
	if request.Currency == "" {
		request.Currency = "VND"
	}
}
