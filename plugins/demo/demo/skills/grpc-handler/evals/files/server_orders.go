package orders

import (
	"context"

	"connectrpc.com/connect"
	orderv1 "github.com/cooli88/contracts2/gen/go/order/v1"
	"github.com/cooli88/order2/internal/store"
)

type Server struct {
	createOrderHandler     *createOrderHandler
	getOrderHandler        *getOrderHandler
	listOrdersHandler      *listOrdersHandler
	checkOrderOwnerHandler *checkOrderOwnerHandler
	cancelOrderHandler     *cancelOrderHandler
}

func NewServer(store store.OrderStore) *Server {
	return &Server{
		createOrderHandler:     newCreateOrderHandler(store),
		getOrderHandler:        newGetOrderHandler(store),
		listOrdersHandler:      newListOrdersHandler(store),
		checkOrderOwnerHandler: newCheckOrderOwnerHandler(store),
		cancelOrderHandler:     newCancelOrderHandler(store),
	}
}

func (s *Server) CreateOrder(
	ctx context.Context,
	req *connect.Request[orderv1.CreateOrderRequest],
) (*connect.Response[orderv1.CreateOrderResponse], error) {
	return s.createOrderHandler.Handle(ctx, req)
}

func (s *Server) GetOrder(
	ctx context.Context,
	req *connect.Request[orderv1.GetOrderRequest],
) (*connect.Response[orderv1.GetOrderResponse], error) {
	return s.getOrderHandler.Handle(ctx, req)
}

func (s *Server) ListOrders(
	ctx context.Context,
	req *connect.Request[orderv1.ListOrdersRequest],
) (*connect.Response[orderv1.ListOrdersResponse], error) {
	return s.listOrdersHandler.Handle(ctx, req)
}

func (s *Server) CheckOrderOwner(
	ctx context.Context,
	req *connect.Request[orderv1.CheckOrderOwnerRequest],
) (*connect.Response[orderv1.CheckOrderOwnerResponse], error) {
	return s.checkOrderOwnerHandler.Handle(ctx, req)
}

func (s *Server) CancelOrder(
	ctx context.Context,
	req *connect.Request[orderv1.CancelOrderRequest],
) (*connect.Response[orderv1.CancelOrderResponse], error) {
	return s.cancelOrderHandler.Handle(ctx, req)
}
