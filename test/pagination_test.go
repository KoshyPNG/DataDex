package dino_test

import (
	api "dino/api"
	handler "dino/handler"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestLireLimitPriorities(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/sites?limit=40", nil)
	request.AddCookie(&http.Cookie{Name: "limit", Value: "10"})
	if got := handler.LireLimit(request, 20); got != 40 {
		t.Fatalf("query limit = %d, want 40", got)
	}

	request = httptest.NewRequest(http.MethodGet, "/sites?limit=15", nil)
	request.AddCookie(&http.Cookie{Name: "limit", Value: "10"})
	if got := handler.LireLimit(request, 20); got != 10 {
		t.Fatalf("cookie limit = %d, want 10", got)
	}

	request = httptest.NewRequest(http.MethodGet, "/sites", nil)
	if got := handler.LireLimit(request, 40); got != 40 {
		t.Fatalf("default limit = %d, want 40", got)
	}
}

func TestHandlersRejectInvalidPages(t *testing.T) {
	tests := []struct {
		path    string
		handler http.HandlerFunc
	}{
		{path: "/dinosaurs?page=0", handler: handler.HandleDinosaures},
		{path: "/dinosaurs?page=-1", handler: handler.HandleDinosaures},
		{path: "/dinosaurs?page=abc", handler: handler.HandleDinosaures},
		{path: "/sites?page=0", handler: handler.HandleSites},
	}
	for _, test := range tests {
		response := httptest.NewRecorder()
		test.handler(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != http.StatusBadRequest {
			t.Errorf("%s status = %d, want %d", test.path, response.Code, http.StatusBadRequest)
		}
	}
}

func TestHandleLimitValidatesAndRedirectsLocally(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodPost,
		"/limit",
		strings.NewReader("limit=40&retour=%2Fdinosaurs%3Fq%3Drex"),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	handler.HandleLimit(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if got, want := response.Header().Get("Location"), "/dinosaurs?q=rex"; got != want {
		t.Errorf("redirect = %q, want %q", got, want)
	}
	cookie := response.Result().Cookies()[0]
	if cookie.Value != "40" || !cookie.HttpOnly || cookie.Path != "/" || cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("unexpected limit cookie: %#v", cookie)
	}

	request = httptest.NewRequest(
		http.MethodPost,
		"/limit",
		strings.NewReader("limit=20&retour=%2F%2Fexample.com"),
	)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response = httptest.NewRecorder()
	handler.HandleLimit(response, request)
	if got := response.Header().Get("Location"); got != "/" {
		t.Errorf("external redirect target = %q, want /", got)
	}

	request = httptest.NewRequest(http.MethodPost, "/limit", strings.NewReader("limit=15"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response = httptest.NewRecorder()
	handler.HandleLimit(response, request)
	if response.Code != http.StatusBadRequest {
		t.Errorf("invalid limit status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestPaginatedTemplatesRender(t *testing.T) {
	handler.LoadPages()
	common := map[string]any{
		"Query":    "",
		"Limit":    20,
		"Retour":   "/dinosaurs",
		"Page":     1,
		"Total":    1,
		"avant":    false,
		"apres":    false,
		"urlAvant": url.Values{"page": {"1"}},
		"urlApres": url.Values{"page": {"2"}},
	}

	dinosaurData := make(map[string]any, len(common)+3)
	for key, value := range common {
		dinosaurData[key] = value
	}
	dinosaurData["Dinosaures"] = []api.Dinosaur{}
	dinosaurData["Filtre"] = handler.Filtredino{}
	dinosaurData["Favoris"] = map[string]bool{}

	siteData := make(map[string]any, len(common)+2)
	for key, value := range common {
		siteData[key] = value
	}
	siteData["Sites"] = []api.Site{}
	siteData["Filtre"] = handler.Filtresites{}

	for _, test := range []struct {
		page string
		data map[string]any
	}{
		{page: "dinosaures.html", data: dinosaurData},
		{page: "sites.html", data: siteData},
	} {
		response := httptest.NewRecorder()
		handler.Afficher(response, http.StatusOK, test.page, test.data)
		if response.Code != http.StatusOK {
			t.Errorf("%s status = %d, want %d", test.page, response.Code, http.StatusOK)
		}
	}
}

func TestListHandlersPreservePaginationFilters(t *testing.T) {
	var dinosaurQuery, siteQuery url.Values
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dinosaurs/":
			dinosaurQuery = r.URL.Query()
			_, _ = io.WriteString(w, `{"count":21,"results":[{"name":"Tyrannosaurus rex","slug":"tyrannosaurus-rex"}]}`)
		case "/sites/":
			siteQuery = r.URL.Query()
			_, _ = io.WriteString(w, `{"count":21,"results":[{"formation_name":"Formation A","discovery_count":1},{"formation_name":"Formation B","discovery_count":5}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer apiServer.Close()

	useAPIClient(t, apiServer.URL, time.Minute)
	useTempWorkingDirectory(t)
	handler.LoadPages()

	dinosaurResponse := httptest.NewRecorder()
	handler.HandleDinosaures(dinosaurResponse, httptest.NewRequest(
		http.MethodGet,
		"/dinosaurs?page=2&limit=10&q=rex&period=cretaceous-late&diet=carnivore",
		nil,
	))
	if dinosaurResponse.Code != http.StatusOK {
		t.Fatalf("dinosaur status = %d, want %d", dinosaurResponse.Code, http.StatusOK)
	}
	for key, want := range map[string]string{
		"page":   "1",
		"limit":  "20",
		"search": "rex",
		"period": "cretaceous-late",
		"diet":   "carnivore",
	} {
		if got := dinosaurQuery.Get(key); got != want {
			t.Errorf("dinosaur API %s = %q, want %q", key, got, want)
		}
	}
	if body := dinosaurResponse.Body.String(); !strings.Contains(body, "Page 2 / 3") ||
		!strings.Contains(body, "page=1") || !strings.Contains(body, "period=cretaceous-late") {
		t.Errorf("dinosaur pagination did not preserve state: %s", body)
	}

	siteResponse := httptest.NewRecorder()
	handler.HandleSites(siteResponse, httptest.NewRequest(
		http.MethodGet,
		"/sites?page=1&limit=10&q=Scollard&country=Canada&min_discoveries=3",
		nil,
	))
	if siteResponse.Code != http.StatusOK {
		t.Fatalf("site status = %d, want %d", siteResponse.Code, http.StatusOK)
	}
	for key, want := range map[string]string{
		"page":    "1",
		"limit":   "10",
		"search":  "Scollard",
		"country": "canada",
	} {
		if got := siteQuery.Get(key); got != want {
			t.Errorf("site API %s = %q, want %q", key, got, want)
		}
	}
	if got := siteQuery.Get("min_discoveries"); got != "" {
		t.Errorf("site API received unsupported min_discoveries = %q", got)
	}
	body := siteResponse.Body.String()
	if !strings.Contains(body, "Formation B") || strings.Contains(body, "Formation A") {
		t.Errorf("minimum discovery filter returned wrong sites: %s", body)
	}
	if !strings.Contains(body, "min_discoveries=3") || !strings.Contains(body, "Page 1 / 3") {
		t.Errorf("site pagination did not preserve state: %s", body)
	}
}
