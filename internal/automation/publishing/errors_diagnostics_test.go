package publishing

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/mirza/telesync/internal/rpc"
)

func TestClassifySendPreservesTimeoutCause(t *testing.T) {
	cause := fmt.Errorf("destination worker request: %w", rpc.ErrTimeout)

	_, failure := classifySend(cause, true)

	if !errors.Is(failure, rpc.ErrTimeout) {
		t.Fatalf("classified failure %T %v does not retain rpc.ErrTimeout", failure, failure)
	}
}

func TestClassifySendPreservesStructuredRPCCause(t *testing.T) {
	cause := rpc.NewError(rpc.CodeInternal, "worker transport diagnostic", 0)

	_, failure := classifySend(cause, true)

	var got *rpc.Error
	if !errors.As(failure, &got) {
		t.Fatalf("classified failure %T %v does not retain the structured RPC error", failure, failure)
	}
	if got.Code != cause.Code {
		t.Fatalf("preserved RPC code = %q, want %q", got.Code, cause.Code)
	}
	if strings.Contains(failure.Error(), cause.Message) {
		t.Fatalf("caller-facing error exposed the underlying worker message: %q", failure.Error())
	}
}
