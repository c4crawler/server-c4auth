package impl

import (
	"context"
	"errors"
	"os"
	"testing"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

type timeoutError struct{}

func (timeoutError) Error() string { return "timeout" }
func (timeoutError) Timeout() bool { return true }

func TestWrapDependencyError(t *testing.T) {
	if err := WrapDependencyError(nil); err != nil {
		t.Fatalf("WrapDependencyError(nil) = %v", err)
	}
	platformErr := apperror.NewNotFoundError("用户不存在", "")
	if got := WrapDependencyError(platformErr); got != platformErr {
		t.Fatalf("WrapDependencyError(platform) = %v, want original", got)
	}
	if got := WrapDependencyError(context.DeadlineExceeded); !errors.Is(got, apperror.ErrDependencyTimeout) {
		t.Fatalf("WrapDependencyError(deadline) = %v", got)
	}
	if got := WrapDependencyError(os.ErrDeadlineExceeded); !errors.Is(got, apperror.ErrDependencyTimeout) {
		t.Fatalf("WrapDependencyError(os deadline) = %v", got)
	}
	if got := WrapDependencyError(timeoutError{}); !errors.Is(got, apperror.ErrDependencyTimeout) {
		t.Fatalf("WrapDependencyError(net timeout) = %v", got)
	}
	if got := WrapDependencyError(errors.New("boom")); !errors.Is(got, apperror.ErrDependency) {
		t.Fatalf("WrapDependencyError(boom) = %v", got)
	}
}
