package dto

type AddToCartRequest struct {
	ProductID string `json:"product_id" validate:"required"`
	Quantity  int    `json:"quantity"   validate:"required,min=1"`
}

type UpdateCartItemRequest struct {
	Quantity int `json:"quantity" validate:"required,min=1"`
}

type CheckoutRequest struct {
	ShippingName    string `json:"shipping_name"    validate:"required"`
	ShippingPhone   string `json:"shipping_phone"   validate:"required"`
	ShippingAddress string `json:"shipping_address" validate:"required"`
	ShippingCity    string `json:"shipping_city"    validate:"required"`
	ShippingNote    string `json:"shipping_note"`
}

type UpdateSubOrderStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=processing shipped delivered cancelled"`
}

// CreateSnapRequest is sent to Midtrans to obtain a Snap token.
type CreateSnapRequest struct {
	OrderID string `json:"order_id" validate:"required"`
}

type SnapResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

// MidtransWebhookPayload mirrors the notification body from Midtrans.
type MidtransWebhookPayload struct {
	TransactionStatus string `json:"transaction_status"`
	OrderID           string `json:"order_id"`
	PaymentType       string `json:"payment_type"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	FraudStatus       string `json:"fraud_status"`
}

type UpdatePayoutRequest struct {
	Status string `json:"status" validate:"required,oneof=transferred"`
	Notes  string `json:"notes"`
}
