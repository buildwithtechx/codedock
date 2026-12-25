package clusters

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestClusterDataReviewRequiresAuthenticatedOwner(t *testing.T) {
	context := echo.New().NewContext(httptest.NewRequest(http.MethodPost, "/review", nil), httptest.NewRecorder())
	if err := (&DataHandler{}).Review(context); err == nil {
		t.Fatal("expected unauthorized error")
	}
}
