package types

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type Data struct {
	Code   int         `json:"code"`
	Info   interface{} `json:"info"` // Dữ liệu có thể là bất kỳ kiểu nào
	Status string      `json:"status"`
	Name   string      `json:"name"`
}

type Profile struct {
	Address          string      `json:"address"`
	ApiKey           string      `json:"api_key"`
	ApiStatus        int         `json:"api_status"`
	BaseRole         string      `json:"base_role"`
	City             string      `json:"city"`
	CompanyName      string      `json:"company_name"`
	Contacts         string      `json:"contacts"`
	Country          int         `json:"country"`
	Created          string      `json:"created"`
	CustomFields     string      `json:"custom_fields"`
	DateFormatID     int         `json:"date_format_id"`
	Email            string      `json:"email"`
	Firstname        string      `json:"firstname"`
	ID               int         `json:"id"`
	Image            string      `json:"image"`
	Lastname         string      `json:"lastname"`
	ManagersAssigned string      `json:"managers_assigned"`
	Menu             interface{} `json:"menu"`
	NumberFormatID   int         `json:"number_format_id"`
	PaymentDetails   string      `json:"payment_details"`
	Permissions      []string    `json:"permissions"`
	Phone            string      `json:"phone"`
	PostalCode       string      `json:"postal_code"`
	Region           string      `json:"region"`
	Role             Role        `json:"role"`
	Status           int         `json:"status"`
	Timezone         string      `json:"timezone"`
	TwoFAEnabled     int         `json:"twoFA_enabled"`
}

type Role struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type ApiResponse struct {
	Response
	Data Data `json:"data"`
}
