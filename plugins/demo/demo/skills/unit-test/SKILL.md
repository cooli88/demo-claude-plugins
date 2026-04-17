---
name: unit-test
description: Write GWT (Given-When-Then) table-driven unit tests for Connect RPC Go services. Covers handlers with mocked clients/stores, validation, error handling, and all code branches.
---

# Write Unit Tests (GWT Pattern)

You are writing unit tests for a Go service using Connect RPC. ALL unit tests MUST follow the GWT (Given-When-Then) table-driven pattern — **no exceptions**.

## Output Location

Unit test files go **alongside the code** they test:
- Source: `internal/domain/orders/grpc_create_order_handler.go`
- Test: `internal/domain/orders/grpc_create_order_handler_test.go`

## GWT Pattern — MANDATORY

All types (`testData`, `testCase`) and `setupTestData` are defined **inside** the test function:

```go
func TestCreateOrderHandler(t *testing.T) {
    // 1. testData — all test state
    type testData struct {
        ctx      context.Context
        t        *testing.T
        handler  *createOrderHandler   // or *Server
        mock     *mockDependency       // mock client or store
        request  *connect.Request[orderv1.CreateOrderRequest]
        response *connect.Response[orderv1.CreateOrderResponse]
        err      error
    }

    // 2. testCase — given/when/then
    type testCase struct {
        name  string
        given func(td *testData)
        when  func(td *testData)
        then  func(td *testData)
    }

    // 3. setupTestData — creates clean state with default happy-path mocks
    setupTestData := func(t *testing.T) *testData {
        mock := &mockDependency{}
        // Setup default happy-path behavior
        mock.someFunc = func(ctx context.Context, ...) (...) {
            return successResult, nil
        }

        handler := newCreateOrderHandler(mock)

        return &testData{
            ctx:     context.Background(),
            t:       t,
            handler: handler,
            mock:    mock,
        }
    }

    // 4. Test cases
    testCases := []testCase{
        {
            name:  "ok, creates order successfully",
            given: func(td *testData) {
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
                require.NoError(td.t, td.err)
                require.NotNil(td.t, td.response)
                assert.NotEmpty(td.t, td.response.Msg.Id)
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
            },
        },
    }

    // 5. Run loop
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
```

### Key Conventions

1. **ALL unit tests MUST be GWT table-driven — no exceptions**
2. **`testData`/`testCase` structs** defined inside each test function
3. **`setupTestData` creates defaults**; `given` overrides for the specific case
4. **`when` ALWAYS present in `testCase` struct** — even when identical across all cases
5. **`then` uses `assert` (non-fatal) and `require` (fatal)**
6. **Test name format**: `"ok, description"` for success, `"not ok, description"` for failures
7. **ONE test per handler** with table-driven GWT cases inside

### Anti-patterns (NEVER use)

- `wantErr bool` or `setupMocks func` struct fields
- Plain `[]struct{input, expected}` table tests without GWT
- Simple `t.Run` subtests without `testData`/`testCase` structs
- Hardcoded `when` in the run loop — always put `when` in the test case

### GWT Phase Rules

| Phase | MUST contain | MUST NOT contain |
|-------|-------------|-----------------|
| `given` | Mock overrides, input preparation | Method calls, assertions |
| `when` | ONLY the call to the method under test | Mock setup, assertions |
| `then` | ONLY assertions and verifications | Mock setup, method calls |

## Mock Patterns

### Discovering Mock Pattern

Before writing mocks, check the project:
1. Look for `internal/store/mock_*.go` or `internal/store/gen/` — use existing mock pattern
2. Look at existing `*_test.go` files in the same package for hand-written mock patterns
3. Follow whatever mock pattern the project already uses

### Gateway Service — Connect RPC Client Mocks

Gateway handlers proxy to a backend service. Mock the Connect RPC client interface:

```go
type mockOrderServiceClient struct {
    createOrderFunc func(context.Context, *connect.Request[orderv1.CreateOrderRequest]) (*connect.Response[orderv1.CreateOrderResponse], error)
    getOrderFunc    func(context.Context, *connect.Request[orderv1.GetOrderRequest]) (*connect.Response[orderv1.GetOrderResponse], error)
}

func (m *mockOrderServiceClient) CreateOrder(ctx context.Context, req *connect.Request[orderv1.CreateOrderRequest]) (*connect.Response[orderv1.CreateOrderResponse], error) {
    if m.createOrderFunc != nil {
        return m.createOrderFunc(ctx, req)
    }
    return nil, errors.New("not implemented")
}
```

### Order Service — Store Mocks

Order handlers use a store interface. Mock the store:

```go
type MockOrderStore struct {
    CreateFunc func(ctx context.Context, order *entity.Order) error
    GetFunc    func(ctx context.Context, id string) (*entity.Order, error)
}

func (m *MockOrderStore) Create(ctx context.Context, order *entity.Order) error {
    if m.CreateFunc != nil {
        return m.CreateFunc(ctx, order)
    }
    return nil
}
```

### Mock Verification

```go
// If using moq-style mocks with Calls():
assert.Len(td.t, td.mockStore.SaveCalls(), 1, "Save should be called once")
savedEntity := td.mockStore.SaveCalls()[0].Order
assert.Equal(td.t, "expected-id", savedEntity.ID)
```

## Connect RPC Error Assertions

```go
// Simple error code check (preferred)
require.Error(td.t, td.err)
assert.Equal(td.t, connect.CodeInvalidArgument, connect.CodeOf(td.err))

// Avoid unnecessarily complex pattern
var connectErr *connect.Error
require.True(td.t, errors.As(td.err, &connectErr))
assert.Equal(td.t, connect.CodeInvalidArgument, connectErr.Code())
```

## What to Test

### For Handlers
- Valid request processing (happy path)
- Each validation rule (nil request, empty required fields, invalid format)
- Not found scenarios
- Store/client error propagation
- Business rule violations

### For Services
- Business logic branches
- Error handling paths
- Edge cases (empty input, boundary values)

## Running Tests

After writing the test, verify it compiles and passes:

```bash
go test -race ./path/to/package/... -run TestFunctionName -v
```
