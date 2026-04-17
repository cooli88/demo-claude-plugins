package isolation

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/suite"

	orderv1 "github.com/cooli88/contracts2/gen/go/order/v1"
)

type OrderTestSuite struct {
	Suite
}

func (s *OrderTestSuite) SetupSuite() {
	s.Suite.SetupSuite()
}

func (s *OrderTestSuite) TestCreateOrder_HappyPath() {
	ctx := context.Background()

	resp, err := s.orderClient.CreateOrder(ctx, connect.NewRequest(&orderv1.CreateOrderRequest{
		UserId: "user-1",
		Item:   "test-item",
		Amount: 100,
	}))

	s.Require().NoError(err)
	s.Equal("order-user-1-001", resp.Msg.Order.Id)
	s.Equal("user-1", resp.Msg.Order.UserId)
	s.Equal("test-item", resp.Msg.Order.Item)
}

func (s *OrderTestSuite) TestGetOrder_NotFound() {
	ctx := context.Background()

	_, err := s.orderClient.GetOrder(ctx, connect.NewRequest(&orderv1.GetOrderRequest{
		Id:     "not-found",
		UserId: "user-1",
	}))

	s.Require().Error(err)
	var connectErr *connect.Error
	s.Require().True(errors.As(err, &connectErr))
	s.Equal(connect.CodeNotFound, connectErr.Code())
}

func (s *OrderTestSuite) TestCheckOrderOwner_PermissionDenied() {
	ctx := context.Background()

	_, err := s.orderClient.CheckOrderOwner(ctx, connect.NewRequest(&orderv1.CheckOrderOwnerRequest{
		OrderId: "order-123",
		UserId:  "unauthorized",
	}))

	s.Require().Error(err)
	var connectErr *connect.Error
	s.Require().True(errors.As(err, &connectErr))
	s.Equal(connect.CodePermissionDenied, connectErr.Code())
}

func TestOrder(t *testing.T) {
	suite.Run(t, new(OrderTestSuite))
}
