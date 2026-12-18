package health

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLiveEndpointReturnsOK(t *testing.T) {
	request := httptest.NewRequest("GET", "/health/live", nil)
	response := httptest.NewRecorder()
	Handler(nil).ServeHTTP(response, request)
	require.Equal(t, 200, response.Code)
}

func TestReadinessTracksDatabase(t *testing.T) {
	available := false
	handler := Handler(func(context.Context) error {
		if available {
			return nil
		}
		return errors.New("db down")
	})
	for _, test := range []struct {
		path  string
		ready bool
		want  int
	}{
		{"/health/ready", false, 503}, {"/health/live", false, 200}, {"/health/ready", true, 200},
	} {
		available = test.ready
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", test.path, nil))
		require.Equal(t, test.want, rec.Code)
	}
}
