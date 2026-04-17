---
name: isolation-test
description: Write isolation (E2E) tests for Connect RPC Go services using suite pattern in test/isolation/ directory. Tests use real running infrastructure (servers, databases) with black-box API testing.
---

# Write Isolation Tests (Suite Pattern)

You are writing isolation (E2E) tests for a Go service using Connect RPC. All isolation tests live in the `test/isolation/` directory and use the suite pattern with testify/suite.

## Output Location

Isolation tests go in `test/isolation/`:
- File: `test/isolation/<feature>_test.go`
- Package: `isolation`
- Suite base: `test/isolation/suite.go`

## IMPORTANT: Black-Box Testing

Isolation tests are **BLACK-BOX** tests:
- Test via **Connect RPC API only** — no direct database access for verification
- Do **NOT** start servers programmatically — connect to **external running** servers
- Do **NOT** use `httptest.Server` — tests hit real running infrastructure
- Verify behavior by calling API endpoints, not by querying DB

## Suite Pattern

### Suite Base

The suite connects to already-running servers:

```go
// test/isolation/suite.go
type Suite struct {
    suite.Suite
    client servicev1connect.ServiceClient
}

func (s *Suite) SetupSuite() {
    serverURL := os.Getenv("SERVICE_URL")
    if serverURL == "" {
        serverURL = "http://localhost:8080" // or :8081 depending on service
    }
    s.client = servicev1connect.NewServiceClient(http.DefaultClient, serverURL)
}
```

### Test Structure

```go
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
    s.NotEmpty(resp.Msg.Order.Id)
}

func TestOrder(t *testing.T) {
    suite.Run(t, new(OrderTestSuite))
}
```

## Service-Specific Patterns

### Gateway Service (port 8080)

Gateway proxies to a mock backend. Mock server has predefined responses:

| Method | Input | Response |
|--------|-------|----------|
| `CreateOrder` | any valid | Returns order with ID `order-{user_id}-001` |
| `GetOrder` | `id="not-found"` | `CodeNotFound` error |
| `CheckOrderOwner` | `user_id="unauthorized"` | `CodePermissionDenied` error |
| `ListOrders` | any | Returns predefined list |

Environment: `GATEWAY_URL` (default: `http://localhost:8080`)

Before running: start mock backend (`task mock`), then start gateway (`task run`).

### Order Service (port 8081)

Order service has real PostgreSQL. Tests create data via API and verify via API:

```go
// Create -> Get verification (black-box)
createResp, err := s.orderClient.CreateOrder(ctx, req)
s.Require().NoError(err)

getResp, err := s.orderClient.GetOrder(ctx, connect.NewRequest(&orderv1.GetOrderRequest{
    Id: createResp.Msg.Id,
}))
s.Require().NoError(err)
s.Equal(createResp.Msg.Id, getResp.Msg.Order.Id)
```

Environment: `ORDER_SERVICE_URL` (default: `http://localhost:8081`)

Before running: start infra (`task infra-up`), then start app (`task run`).

## Connect RPC Error Assertions

```go
_, err := s.orderClient.GetOrder(ctx, connect.NewRequest(&orderv1.GetOrderRequest{
    Id: "non-existent",
}))
s.Require().Error(err)
var connectErr *connect.Error
s.Require().True(errors.As(err, &connectErr))
s.Equal(connect.CodeNotFound, connectErr.Code())
```

## Test Consolidation Rule

**Combine related scenarios** into comprehensive tests (max 5):

DO:
- `TestOrderCRUD_HappyPath` — Create -> Get -> List -> CheckOwner
- `TestOrderCRUD_ValidationErrors` — all validation errors in one test
- `TestOrderCRUD_NotFoundErrors` — all not found scenarios
- `TestOrderCRUD_PermissionDenied` — ownership with wrong user

DON'T:
- Separate test per endpoint
- Many small tests for individual error cases

## Data Isolation

- Use unique data per test (UUIDs or unique strings)
- Tests must be idempotent
- No shared fixtures between tests
- No manual cleanup needed

## Running Isolation Tests

```bash
# Start infrastructure first, then:
go test ./test/isolation/... -v
```
