package assembler

import (
	"gin-layered-skeleton/internal/do"
	"gin-layered-skeleton/internal/dto"
)

// AccountDOToDTO selects the account fields exposed by the API.
func AccountDOToDTO(account do.Account) dto.AccountGetResponse {
	return dto.AccountGetResponse{
		AccountNo: account.AccountNo,
		Currency:  account.Currency,
		Balance:   account.Balance,
	}
}
