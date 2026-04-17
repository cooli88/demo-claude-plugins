---
name: grpc-handler
description: Create a new Connect RPC handler for Go services following established project patterns. Covers handler file, server registration, store layer, converter, and error handling.
user_invocable: true
---

# Create Connect RPC Handler

You are creating a new Connect RPC handler for a Go service. Follow every step below precisely — the project has strict conventions.

## Step 0: Gather Information

Before writing any code, determine:
1. **RPC method name** (e.g., `UpdateOrder`, `DeleteOrder`, `CancelOrder`)
2. **Proto request/response types** — check generated code in the contracts module
3. **Required dependencies** — which stores/services does the handler need?
4. **Business logic** — what validation rules and error scenarios apply?

If the user hasn't specified these, ask before proceeding. Study existing handlers in the target directory to understand local conventions.

## Step 1: Create Handler File

**File**: `internal/domain/orders/grpc_{method_name_snake}_handler.go`

```go
package orders

import (
    "context"

    "connectrpc.com/connect"
    orderv1 "github.com/cooli88/contracts2/gen/go/order/v1"
)

type updateOrderHandler struct {
    store store.OrderStore
}

func newUpdateOrderHandler(store store.OrderStore) *updateOrderHandler {
    return &updateOrderHandler{store: store}
}

func (h *updateOrderHandler) Handle(
    ctx context.Context,
    req *connect.Request[orderv1.UpdateOrderRequest],
) (*connect.Response[orderv1.UpdateOrderResponse], error) {
    if err := h.validate(req.Msg); err != nil {
        return nil, err
    }

    // Business logic + store call here

    return connect.NewResponse(&orderv1.UpdateOrderResponse{
        // response fields
    }), nil
}

func (h *updateOrderHandler) validate(req *orderv1.UpdateOrderRequest) error {
    if req.Id == "" {
        return connect.NewError(connect.CodeInvalidArgument, nil)
    }
    return nil
}
```

### Handler rules:
- **One handler per file**, named `grpc_{snake_case_method}_handler.go`
- Struct is **private** with dependency fields
- Constructor: `newXxxHandler(deps...) *xxxHandler`
- Public method: `Handle(ctx, req) (resp, error)`
- Private method: `validate(req) error`
- Flow: **validate -> business logic -> store call -> convert -> response**
- Never log inside handlers — errors propagate via Connect RPC codes

## Step 2: Register in server.go

Edit `internal/domain/orders/server.go`:

1. Add handler field to `Server` struct
2. Initialize in `NewServer()`
3. Add delegating method matching the Connect RPC service interface

```go
func (s *Server) UpdateOrder(
    ctx context.Context,
    req *connect.Request[orderv1.UpdateOrderRequest],
) (*connect.Response[orderv1.UpdateOrderResponse], error) {
    return s.updateOrderHandler.Handle(ctx, req)
}
```

## Step 3: Store Layer (if needed)

If the handler requires a new store operation:
1. Add method to `OrderStore` interface in `internal/store/order.go`
2. Implement in `PostgresStore`
3. Add to `MockOrderStore`

## Step 4: Converter (if needed)

Reuse existing converters in `converter.go`. Add new mappings if needed.

## Step 5: Error Handling

| Scenario | Code |
|----------|------|
| Missing or invalid input | `connect.CodeInvalidArgument` |
| Entity not found | `connect.CodeNotFound` |
| Authorization/ownership failure | `connect.CodePermissionDenied` |
| Unexpected internal error | `connect.CodeInternal` |

For NotFound, always check with `errors.Is`:
```go
if errors.Is(err, store.ErrOrderNotFound) {
    return nil, connect.NewError(connect.CodeNotFound, err)
}
return nil, connect.NewError(connect.CodeInternal, err)
```

## Step 6: Verify

```bash
task build  # Ensure compilation
task lint   # Check lint
task test   # Verify existing tests pass
```

## After Handler is Created

Suggest to the user that they write tests using the `test-writer` agent, which will create comprehensive unit and isolation tests in parallel.
