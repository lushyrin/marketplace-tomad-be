package service

import (
	"errors"
	"tomad/internal/dto"
	models "tomad/internal/model"
	"tomad/internal/repository"
)

type OrderService interface {
	Checkout(userID string, req dto.CheckoutRequest) (*models.Order, error)
	GetOrder(userID, orderID string) (*models.Order, error)
	ListOrders(userID string, page, limit int) ([]models.Order, int64, error)
	ListSellerSubOrders(userID string, page, limit int) ([]models.SubOrder, int64, error)
	UpdateSubOrderStatus(userID, subOrderID string, req dto.UpdateSubOrderStatusRequest) (*models.SubOrder, error)
}

type orderService struct {
	orderRepo   repository.OrderRepository
	cartRepo    repository.CartRepository
	productRepo repository.ProductRepository
	shopRepo    repository.ShopRepository
	payoutRepo  repository.PayoutRepository
}

func NewOrderService(
	orderRepo repository.OrderRepository,
	cartRepo repository.CartRepository,
	productRepo repository.ProductRepository,
	shopRepo repository.ShopRepository,
	payoutRepo repository.PayoutRepository,
) OrderService {
	return &orderService{orderRepo, cartRepo, productRepo, shopRepo, payoutRepo}
}

func (s *orderService) Checkout(userID string, req dto.CheckoutRequest) (*models.Order, error) {
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("cart not found")
	}
	if len(cart.Items) == 0 {
		return nil, errors.New("cart is empty")
	}

	type shopGroup struct {
		shopID   string
		items    []models.CartItem
		subtotal int64
	}
	shopMap := map[string]*shopGroup{}

	for _, item := range cart.Items {
		product, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			return nil, errors.New("product not found: " + item.ProductID)
		}
		if !product.IsActive {
			return nil, errors.New("product is no longer available: " + product.Name)
		}
		if product.Stock < item.Quantity {
			return nil, errors.New("insufficient stock for: " + product.Name)
		}

		sg, ok := shopMap[product.ShopID]
		if !ok {
			sg = &shopGroup{shopID: product.ShopID}
			shopMap[product.ShopID] = sg
		}
		sg.items = append(sg.items, item)
		sg.subtotal += product.Price * int64(item.Quantity)
	}

	var totalAmount int64
	for _, sg := range shopMap {
		totalAmount += sg.subtotal
	}

	order := &models.Order{
		UserID:          userID,
		Status:          models.OrderStatusPending,
		TotalAmount:     totalAmount,
		ShippingName:    req.ShippingName,
		ShippingPhone:   req.ShippingPhone,
		ShippingAddress: req.ShippingAddress,
		ShippingCity:    req.ShippingCity,
		ShippingNote:    req.ShippingNote,
	}

	for shopID, sg := range shopMap {
		subOrder := models.SubOrder{
			ShopID:   shopID,
			Status:   models.OrderStatusPending,
			Subtotal: sg.subtotal,
		}
		for _, cartItem := range sg.items {
			product, _ := s.productRepo.FindByID(cartItem.ProductID)
			lineTotal := product.Price * int64(cartItem.Quantity)
			subOrder.Items = append(subOrder.Items, models.OrderItem{
				ProductID:   cartItem.ProductID,
				ProductName: product.Name,
				Price:       product.Price,
				Quantity:    cartItem.Quantity,
				Subtotal:    lineTotal,
			})
		}
		order.SubOrders = append(order.SubOrders, subOrder)
	}

	if err := s.orderRepo.Create(order); err != nil {
		return nil, err
	}

	for _, item := range cart.Items {
		if err := s.productRepo.DecrementStock(item.ProductID, item.Quantity); err != nil {
			return nil, errors.New("failed to decrement stock for product: " + item.ProductID)
		}
	}

	if err := s.cartRepo.ClearItems(cart.ID); err != nil {
		return nil, errors.New("failed to clear cart")
	}

	return s.orderRepo.FindByID(order.ID)
}

func (s *orderService) GetOrder(userID, orderID string) (*models.Order, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, errors.New("order not found")
	}
	if order.UserID != userID {
		return nil, errors.New("order not found")
	}
	return order, nil
}

func (s *orderService) ListOrders(userID string, page, limit int) ([]models.Order, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	return s.orderRepo.ListByUserID(userID, page, limit)
}

func (s *orderService) ListSellerSubOrders(userID string, page, limit int) ([]models.SubOrder, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	shop, err := s.shopRepo.FindByUserID(userID)
	if err != nil {
		return nil, 0, errors.New("shop not found")
	}
	return s.orderRepo.ListSubOrdersByShopID(shop.ID, page, limit)
}

func (s *orderService) UpdateSubOrderStatus(userID, subOrderID string, req dto.UpdateSubOrderStatusRequest) (*models.SubOrder, error) {
	shop, err := s.shopRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("shop not found")
	}

	subOrder, err := s.orderRepo.FindSubOrderByID(subOrderID)
	if err != nil {
		return nil, errors.New("sub-order not found")
	}
	if subOrder.ShopID != shop.ID {
		return nil, errors.New("sub-order does not belong to your shop")
	}

	newStatus := models.OrderStatus(req.Status)
	if err := validateSubOrderTransition(subOrder.Status, newStatus); err != nil {
		return nil, err
	}

	if err := s.orderRepo.UpdateSubOrderStatus(subOrderID, newStatus); err != nil {
		return nil, err
	}

	if newStatus == models.OrderStatusDelivered {
		payout := &models.Payout{
			ShopID:     shop.ID,
			SubOrderID: subOrderID,
			Amount:     subOrder.Subtotal,
			Status:     models.PayoutStatusPending,
		}
		if err := s.payoutRepo.Create(payout); err != nil {
			return nil, errors.New("failed to create payout record")
		}
		if err := s.shopRepo.IncrementTotalSales(shop.ID, len(subOrder.Items)); err != nil {
			return nil, errors.New("failed to update shop sales count")
		}
	}

	return s.orderRepo.FindSubOrderByID(subOrderID)
}

func validateSubOrderTransition(current, next models.OrderStatus) error {
	allowed := map[models.OrderStatus][]models.OrderStatus{
		models.OrderStatusPending:    {models.OrderStatusProcessing, models.OrderStatusCancelled},
		models.OrderStatusProcessing: {models.OrderStatusShipped, models.OrderStatusCancelled},
		models.OrderStatusShipped:    {models.OrderStatusDelivered},
		models.OrderStatusDelivered:  {},
		models.OrderStatusCancelled:  {},
	}
	for _, a := range allowed[current] {
		if a == next {
			return nil
		}
	}
	return errors.New("invalid status transition from " + string(current) + " to " + string(next))
}
