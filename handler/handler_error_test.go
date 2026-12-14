package dino

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	api "dino/api"
)

func TestHandleErrorRendersErrorPage(t *testing.T) {
	LoadPages()

	response := httptest.NewRecorder()
	HandleError(response, api.ErrBadGateway)

	if response.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadGateway)
	}
	body := response.Body.String()
	if !strings.Contains(body, "<h1>Service indisponible</h1>") {
		t.Errorf("body does not contain the error page title: %s", body)
	}
	if strings.Contains(body, "Page 0") {
		t.Errorf("error page unexpectedly contains pagination: %s", body)
	}
}
