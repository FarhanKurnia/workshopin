package dto

// OrganizerOnboardingRequest is the payload for organizer onboarding.
type OrganizerOnboardingRequest struct {
	OrganizationName  string `json:"organization_name" binding:"required,min=2,max=200"`
	Description       string `json:"description" binding:"required,min=10"`
	InstagramURL      string `json:"instagram_url" binding:"omitempty,url"`
	WebsiteURL        string `json:"website_url" binding:"omitempty,url"`
	BankUUID          string `json:"bank_uuid" binding:"required"`
	BankAccountName   string `json:"bank_account_name" binding:"required,min=2,max=200"`
	BankAccountNumber string `json:"bank_account_number" binding:"required,min=5,max=30"`
}

// OrganizerUpdateRequest is the payload for updating organizer profile fields.
type OrganizerUpdateRequest struct {
	OrganizationName string `json:"organization_name" binding:"omitempty,min=2,max=200"`
	Description      string `json:"description" binding:"omitempty,min=10"`
	InstagramURL     string `json:"instagram_url" binding:"omitempty,url"`
	WebsiteURL       string `json:"website_url" binding:"omitempty,url"`
}

// BankAccountResponse represents a bank account in organizer API responses.
type BankAccountResponse struct {
	UUID              string `json:"uuid"`
	BankName          string `json:"bank_name"`
	BankAccountName   string `json:"bank_account_name"`
	BankAccountNumber string `json:"bank_account_number"`
}

// OrganizerResponse represents an organizer in API responses.
type OrganizerResponse struct {
	UUID               string                `json:"uuid"`
	OrganizationName   string                `json:"organization_name"`
	Description        string                `json:"description"`
	VerificationStatus string                `json:"verification_status"`
	FraudStatus        string                `json:"fraud_status"`
	InstagramURL       string                `json:"instagram_url,omitempty"`
	WebsiteURL         string                `json:"website_url,omitempty"`
	BankAccounts       []BankAccountResponse `json:"bank_accounts,omitempty"`
	CreatedAt          string                `json:"created_at"`
}
