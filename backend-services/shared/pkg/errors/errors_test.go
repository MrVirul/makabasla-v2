package errors

import (
	"net/http"
	"testing"

	"google.golang.org/grpc/codes"
)

func TestAppError_FormattingAndGRPCMapping(t *testing.T) {
	err := New(http.StatusBadRequest, "invalid field %s", "plate_number")
	if err.Error() != "invalid field plate_number" {
		t.Fatalf("unexpected Error()=%q", err.Error())
	}

	cases := []struct {
		appErr *AppError
		want   codes.Code
	}{
		{ErrNotFound, codes.NotFound},
		{ErrUnauthorized, codes.Unauthenticated},
		{ErrBadRequest, codes.InvalidArgument},
		{ErrInternal, codes.Internal},
		{New(http.StatusTeapot, "other"), codes.Internal},
	}

	for _, tc := range cases {
		st := tc.appErr.ToGRPCStatus()
		if st.Code() != tc.want {
			t.Errorf("code=%d -> grpc=%v, want %v", tc.appErr.Code, st.Code(), tc.want)
		}
		if st.Message() != tc.appErr.Message {
			t.Errorf("message=%q, want %q", st.Message(), tc.appErr.Message)
		}
	}
}
