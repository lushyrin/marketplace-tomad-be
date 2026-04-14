package service

import (
	"bytes"
	"crypto/sha512"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
	"tomad/internal/dto"
	models "tomad/internal/model"
	"tomad/internal/repository"
)

type PaymentService interface {
	CreateSnapToken(userID, orderID string) (*dto.SnapResponse, error)
	HandleWebhook(payload dto.MidtransWebhookPayload) error

	// Admin payouts
	ListPayouts(status models.PayoutStatus, page, limit int) ([]models.Payout, int64, error)
	UpdatePayout(payoutID string, req dto.UpdatePayoutRequest) (*models.Payout, error)
}

type paymentService struct {
	paymentRepo repository.PaymentRepository
	orderRepo   repository.OrderRepository
	payoutRepo  repository.PayoutRepository
	serverKey   string
	sandbox     bool
}

func NewPaymentService(
	paymentRepo repository.PaymentRepository,
	orderRepo repository.OrderRepository,
	payoutRepo repository.PayoutRepository,
	serverKey string,
	sandbox bool,
) PaymentService {
	return &paymentService{paymentRepo, orderRepo, payoutRepo, serverKey, sandbox}
}

func (s *paymentService) snapBaseURL() string {
	if s.sandbox {
		return "https://app.sandbox.midtrans.com/snap/v1/transactions"
	}
	return "https://app.midtrans.com/snap/v1/transactions"
}

// CreateSnapToken calls Midtrans Snap API and persists the token.
func (s *paymentService) CreateSnapToken(userID, orderID string) (*dto.SnapResponse, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, errors.New("order not found")
	}
	if order.UserID != userID {
		return nil, errors.New("order not found")
	}
	if order.Status != models.OrderStatusPending {
		return nil, errors.New("order is not in pending state")
	}

	// Idempotency: return existing token if already generated
	if existing, err := s.paymentRepo.FindByOrderID(orderID); err == nil && existing.SnapToken != "" {
		return &dto.SnapResponse{
			Token:       existing.SnapToken,
			RedirectURL: s.redirectURL(existing.SnapToken),
		}, nil
	}

	midtransOrderID := fmt.Sprintf("TOMAD-%s", orderID)

	// Build Snap request payload
	snapPayload := map[string]interface{}{
		"transaction_details": map[string]interface{}{
			"order_id":     midtransOrderID,
			"gross_amount": order.TotalAmount,
		},
		"customer_details": map[string]interface{}{
			"first_name": order.ShippingName,
			"phone":      order.ShippingPhone,
		},
	}

	body, _ := json.Marshal(snapPayload)
	req, err := http.NewRequest(http.MethodPost, s.snapBaseURL(), bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(s.serverKey, "")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, errors.New("failed to contact Midtrans: " + err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("midtrans returned status %d", resp.StatusCode)
	}

	var snapResp struct {
		Token       string `json:"token"`
		RedirectURL string `json:"redirect_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&snapResp); err != nil {
		return nil, errors.New("failed to decode Midtrans response")
	}

	// Persist payment record
	payment := &models.Payment{
		OrderID:         orderID,
		MidtransOrderID: midtransOrderID,
		SnapToken:       snapResp.Token,
		Status:          models.PaymentStatusPending,
		Amount:          order.TotalAmount,
	}
	if err := s.paymentRepo.Create(payment); err != nil {
		// If already exists (race condition), that's fine
		if existing, ferr := s.paymentRepo.FindByOrderID(orderID); ferr == nil {
			return &dto.SnapResponse{Token: existing.SnapToken, RedirectURL: snapResp.RedirectURL}, nil
		}
		return nil, err
	}

	return &dto.SnapResponse{Token: snapResp.Token, RedirectURL: snapResp.RedirectURL}, nil
}

// HandleWebhook processes Midtrans payment notifications.
func (s *paymentService) HandleWebhook(payload dto.MidtransWebhookPayload) error {
	// Verify signature: SHA512(order_id + status_code + gross_amount + server_key)
	// Midtrans sends status_code in the webhook; we derive it from transaction_status
	statusCode := transactionStatusToCode(payload.TransactionStatus)
	raw := fmt.Sprintf("%s%s%s%s", payload.OrderID, statusCode, payload.GrossAmount, s.serverKey)
	h := sha512.New()
	h.Write([]byte(raw))
	expected := fmt.Sprintf("%x", h.Sum(nil))

	if expected != payload.SignatureKey {
		return errors.New("invalid signature")
	}

	payment, err := s.paymentRepo.FindByMidtransOrderID(payload.OrderID)
	if err != nil {
		return errors.New("payment record not found")
	}

	switch payload.TransactionStatus {
	case "capture", "settlement":
		if payload.FraudStatus == "accept" || payload.FraudStatus == "" {
			now := time.Now()
			payment.Status = models.PaymentStatusPaid
			payment.PaymentType = payload.PaymentType
			payment.PaidAt = &now
			if err := s.paymentRepo.Update(payment); err != nil {
				return err
			}
			// Advance order to paid
			return s.orderRepo.UpdateStatus(payment.OrderID, models.OrderStatusPaid)
		}
	case "deny", "cancel", "expire":
		payment.Status = models.PaymentStatusFailed
		if payload.TransactionStatus == "expire" {
			payment.Status = models.PaymentStatusExpired
		}
		if err := s.paymentRepo.Update(payment); err != nil {
			return err
		}
		return s.orderRepo.UpdateStatus(payment.OrderID, models.OrderStatusCancelled)
	case "pending":
		// no-op
	}

	return nil
}

func (s *paymentService) ListPayouts(status models.PayoutStatus, page, limit int) ([]models.Payout, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	return s.payoutRepo.ListAll(status, page, limit)
}

func (s *paymentService) UpdatePayout(payoutID string, req dto.UpdatePayoutRequest) (*models.Payout, error) {
	payout, err := s.payoutRepo.FindByID(payoutID)
	if err != nil {
		return nil, errors.New("payout not found")
	}
	if payout.Status != models.PayoutStatusPending {
		return nil, errors.New("payout already processed")
	}

	now := time.Now()
	payout.Status = models.PayoutStatusTransferred
	payout.Notes = req.Notes
	payout.TransferredAt = &now

	if err := s.payoutRepo.Update(payout); err != nil {
		return nil, err
	}
	return payout, nil
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func (s *paymentService) redirectURL(token string) string {
	if s.sandbox {
		return "https://app.sandbox.midtrans.com/snap/v2/vtweb/" + token
	}
	return "https://app.midtrans.com/snap/v2/vtweb/" + token
}

func transactionStatusToCode(status string) string {
	codes := map[string]int{
		"capture":    200,
		"settlement": 200,
		"pending":    201,
		"deny":       202,
		"cancel":     200,
		"expire":     407,
	}
	if c, ok := codes[status]; ok {
		return strconv.Itoa(c)
	}
	return "200"
}
