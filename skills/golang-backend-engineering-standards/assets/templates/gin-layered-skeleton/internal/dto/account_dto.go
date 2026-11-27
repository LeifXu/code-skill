package dto

// AccountGetRequest defines the account query contract.
type AccountGetRequest struct {
	AccountNo string `form:"accountNo" binding:"required"`
}

// AccountGetResponse defines the outward-facing account response contract.
type AccountGetResponse struct {
	AccountNo string `json:"accountNo"`
	Currency  string `json:"currency"`
	Balance   string `json:"balance"`
}
