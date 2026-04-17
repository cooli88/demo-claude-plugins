package orders

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"
	orderv1 "github.com/cooli88/contracts2/gen/go/order/v1"
	"github.com/cooli88/order2/internal/entity"
	"github.com/cooli88/order2/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateOrderHandler(t *testing.T) {
	// Define testData struct locally - stores all test dependencies and results
	type testData struct {
		ctx         context.Context
		t           *testing.T
		handler     *createOrderHandler
		mockStore   *store.MockOrderStore
		request     *connect.Request[orderv1.CreateOrderRequest]
		response    *connect.Response[orderv1.CreateOrderResponse]
		err         error
		createCalls []*entity.Order
	}

	// Define testCase struct locally - GWT pattern is MANDATORY
	type testCase struct {
		name  string
		given func(*testData)
		when  func(*testData)
		then  func(*testData)
	}

	// Setup function creates isolated test data for each test case
	setupTestData := func(t *testing.T) *testData {
		td := &testData{
			ctx:         context.Background(),
			t:           t,
			createCalls: make([]*entity.Order, 0),
		}

		td.mockStore = &store.MockOrderStore{}

		// Setup default mock behavior - successful create that captures the order
		td.mockStore.CreateFunc = func(_ context.Context, order *entity.Order) error {
			td.createCalls = append(td.createCalls, order)
			return nil
		}

		td.handler = newCreateOrderHandler(td.mockStore)

		return td
	}

	testCases := []testCase{
		{
			name: "ok, creates order successfully with valid input",
			given: func(td *testData) {
				td.request = connect.NewRequest(&orderv1.CreateOrderRequest{
					UserId: "user-123",
					Item:   "Test Item",
					Amount: 100.50,
				})
			},
			when: func(td *testData) {
				td.response, td.err = td.handler.Handle(td.ctx, td.request)
			},
			then: func(td *testData) {
				require.NoError(td.t, td.err)
				require.NotNil(td.t, td.response)

				assert.NotEmpty(td.t, td.response.Msg.Order.Id)
				assert.Equal(td.t, "user-123", td.response.Msg.Order.UserId)
				assert.Equal(td.t, "Test Item", td.response.Msg.Order.Item)

				// Verify store was called
				assert.Len(td.t, td.createCalls, 1, "Store.Create should be called once")
				savedOrder := td.createCalls[0]
				assert.Equal(td.t, "user-123", savedOrder.UserID)
			},
		},
		{
			name: "not ok, empty user_id returns InvalidArgument",
			given: func(td *testData) {
				td.request = connect.NewRequest(&orderv1.CreateOrderRequest{
					UserId: "",
					Item:   "Test Item",
					Amount: 100,
				})
			},
			when: func(td *testData) {
				td.response, td.err = td.handler.Handle(td.ctx, td.request)
			},
			then: func(td *testData) {
				require.Error(td.t, td.err)
				assert.Equal(td.t, connect.CodeInvalidArgument, connect.CodeOf(td.err))
				assert.Len(td.t, td.createCalls, 0, "Store should not be called")
			},
		},
		{
			name: "not ok, store error returns Internal",
			given: func(td *testData) {
				td.mockStore.CreateFunc = func(_ context.Context, order *entity.Order) error {
					return errors.New("database connection failed")
				}
				td.request = connect.NewRequest(&orderv1.CreateOrderRequest{
					UserId: "user-123",
					Item:   "Test Item",
					Amount: 100,
				})
			},
			when: func(td *testData) {
				td.response, td.err = td.handler.Handle(td.ctx, td.request)
			},
			then: func(td *testData) {
				require.Error(td.t, td.err)
				assert.Equal(td.t, connect.CodeInternal, connect.CodeOf(td.err))
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			td := setupTestData(t)
			td.t = t
			tc.given(td)
			tc.when(td)
			tc.then(td)
		})
	}
}
