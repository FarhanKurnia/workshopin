package constants

// Verification Status
const (
	VerificationPending  = "pending"
	VerificationApproved = "approved"
	VerificationRejected = "rejected"
)

// Fraud Status
const (
	FraudSafe   = "safe"
	FraudReview = "review"
	FraudBlocked = "blocked"
)

// Event Type
const (
	EventTypeOnline  = "online"
	EventTypeOffline = "offline"
	EventTypeHybrid  = "hybrid"
)

// Event Visibility
const (
	VisibilityDraft     = "draft"
	VisibilityPublished = "published"
	VisibilityCompleted = "completed"
	VisibilityCancelled = "cancelled"
)

// Payment Method
const (
	PaymentQRIS       = "qris"
	PaymentVA         = "va"
	PaymentEWallet    = "ewallet"
	PaymentCreditCard = "credit_card"
)

// Payment Gateway
const (
	GatewayXendit  = "xendit"
	GatewayMidtrans = "midtrans"
)

// Payment Status
const (
	PaymentPending  = "pending"
	PaymentPaid     = "paid"
	PaymentExpired  = "expired"
	PaymentFailed   = "failed"
	PaymentRefunded = "refunded"
)

// Settlement Status
const (
	SettlementPending    = "pending"
	SettlementProcessing = "processing"
	SettlementCompleted  = "completed"
	SettlementHeld       = "held"
)

// Refund Status
const (
	RefundPending   = "pending"
	RefundApproved  = "approved"
	RefundRejected  = "rejected"
	RefundCompleted = "completed"
)

// Attendance Status
const (
	AttendanceRegistered = "registered"
	AttendanceCheckedIn  = "checked_in"
	AttendanceCancelled  = "cancelled"
)

// Support Ticket Category
const (
	SupportPlatformIssue = "platform_issue"
	SupportPaymentIssue  = "payment_issue"
	SupportOrganizerIssue = "organizer_issue"
)

// Support Ticket Status
const (
	SupportOpen       = "open"
	SupportInProgress = "in_progress"
	SupportResolved   = "resolved"
	SupportClosed     = "closed"
)
