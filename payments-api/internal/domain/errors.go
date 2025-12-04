package domain

import "fmt"

var (
	ErrAccountNotFound  = fmt.Errorf("account not found")
	ErrDuplicatedAPIKey = fmt.Errorf("duplicated API key")
)
