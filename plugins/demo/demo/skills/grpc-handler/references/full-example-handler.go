package orders

import (
	"context"
	"time"

	"connectrpc.com/connect"
	orderv1 "github.com/cooli88/contracts2/gen/go/order/v1"
	"github.com/cooli88/order2/internal/entity"
	"github.com/cooli88/order2/internal/store"
	"github.com/google/uuid"
)

type createOrderHandler struct {
	store   store.OrderStore
	nowFunc func() time.Time
}

func newCreateOrderHandler(store store.OrderStore) *createOrderHandler {
	return &createOrderHandler{
		store:   store,
		nowFunc: time.Now,
	}
}

func (h *createOrderHandler) Handle(
	ctx context.Context,
	req *connect.Request[orderv1.CreateOrderRequest],
) (*connect.Response[orderv1.CreateOrderResponse], error) {
	if err := h.validate(req.Msg); err != nil {
		return nil, err
	}

	order := h.mapOrder(req.Msg)

	if err := h.store.Create(ctx, order); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return connect.NewResponse(&orderv1.CreateOrderResponse{
		Order: entityToProto(order),
	}), nil
}

func (h *createOrderHandler) mapOrder(req *orderv1.CreateOrderRequest) *entity.Order {
	return &entity.Order{
		ID:        uuid.New().String(),
		UserID:    req.UserId,
		Item:      req.Item,
		Amount:    req.Amount,
		Status:    entity.OrderStatusNew,
		CreatedAt: h.nowFunc().UTC(),
	}
}

func (h *createOrderHandler) validate(req *orderv1.CreateOrderRequest) error {
	if req.UserId == "" {
		return connect.NewError(connect.CodeInvalidArgument, nil)
	}
	if req.Item == "" {
		return connect.NewError(connect.CodeInvalidArgument, nil)
	}
	if req.Amount <= 0 {
		return connect.NewError(connect.CodeInvalidArgument, nil)
	}
	return nil
}
