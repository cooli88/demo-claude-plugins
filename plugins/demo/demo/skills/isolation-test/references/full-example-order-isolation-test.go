package isolation

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	orderv1 "github.com/cooli88/contracts2/gen/go/order/v1"
	"github.com/stretchr/testify/suite"
)

type CreateOrderSuite struct {
	Suite
}

func TestCreateOrderSuite(t *testing.T) {
	suite.Run(t, new(CreateOrderSuite))
}

func (s *CreateOrderSuite) TestCreateOrder_Success() {
	s.WithAllure("CreateOrder_Success", "Verify successful order creation with valid data")

	ctx := context.Background()
	userID := s.GenerateUserID()

	// Create order
	order := s.CreateOrder(ctx, userID, "Test Product", 199.99)

	// Verify response
	s.Require().NotEmpty(order.Id, "Order ID should be generated")
	s.Require().Equal(userID, order.UserId, "User ID should match")
	s.Require().Equal("Test Product", order.Item, "Item should match")

	// Verify via GetOrder API (BLACK-BOX)
	getResp, err := s.orderClient.GetOrder(ctx, connect.NewRequest(&orderv1.GetOrderRequest{
		Id: order.Id,
	}))
	s.Require().NoError(err)
	s.Require().Equal(order.Id, getResp.Msg.Order.Id)
	s.Require().Equal(userID, getResp.Msg.Order.UserId)
}

func (s *CreateOrderSuite) TestCreateOrder_ValidationErrors() {
	s.WithAllure("CreateOrder_ValidationErrors", "Verify validation errors for invalid input")

	ctx := context.Background()

	testCases := []struct {
		name    string
		userID  string
		item    string
		amount  float64
		wantErr connect.Code
	}{
		{"empty_user_id", "", "Test Item", 10.00, connect.CodeInvalidArgument},
		{"empty_item", s.GenerateUserID(), "", 10.00, connect.CodeInvalidArgument},
		{"zero_amount", s.GenerateUserID(), "Test Item", 0, connect.CodeInvalidArgument},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			_, err := s.orderClient.CreateOrder(ctx, connect.NewRequest(&orderv1.CreateOrderRequest{
				UserId: tc.userID,
				Item:   tc.item,
				Amount: tc.amount,
			}))

			s.Require().Error(err)
			var connectErr *connect.Error
			s.Require().ErrorAs(err, &connectErr)
			s.Require().Equal(tc.wantErr, connectErr.Code())
		})
	}
}
