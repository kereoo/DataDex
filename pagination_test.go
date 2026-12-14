package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

func TestPageWindow(t *testing.T) {
	cases := []struct {
		current, total int
		want           []int
	}{
		{1, 1, []int{1}},
		{1, 3, []int{1, 2, 3}},
		{6, 50, []int{1, pageGap, 4, 5, 6, 7, 8, pageGap, 50}},
		{1, 50, []int{1, 2, 3, pageGap, 50}},
		{50, 50, []int{1, pageGap, 48, 49, 50}},
		{4, 7, []int{1, 2, 3, 4, 5, 6, 7}},
	}
	for _, c := range cases {
		if got := pageWindow(c.current, c.total, 2); !reflect.DeepEqual(got, c.want) {
			t.Errorf("pageWindow(%d, %d) = %v, want %v", c.current, c.total, got, c.want)
		}
	}
}

func TestTotalPages(t *testing.T) {
	if got := totalPages(41, 20, 1, true); got != 3 {
		t.Errorf("totalPages(41) = %d, want 3", got)
	}
	// Total inconnu : la page courante et la suivante s'il reste des résultats.
	if got := totalPages(0, 20, 4, true); got != 5 {
		t.Errorf("totalPages(0, page 4, hasMore) = %d, want 5", got)
	}
	if got := totalPages(0, 20, 4, false); got != 4 {
		t.Errorf("totalPages(0, page 4) = %d, want 4", got)
	}
}

func TestParsePageRejectsInvalidValues(t *testing.T) {
	for _, raw := range []string{"0", "-1", "abc"} {
		if _, err := parsePage(raw); err == nil {
			t.Errorf("parsePage(%q) accepted an invalid page", raw)
		}
	}
	if page, err := parsePage(""); err != nil || page != 1 {
		t.Errorf("parsePage(\"\") = %d, %v; want 1", page, err)
	}
}

func TestCatalogHandlerPaginatesByPageNumber(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("page[offset]"); got != "40" {
			t.Errorf("upstream offset = %q, want 40", got)
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"1","attributes":{"canonicalTitle":"A","subtype":"TV"}}],"meta":{"count":95}}`))
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL + "/api/edge/anime")
	if err != nil {
		t.Fatal(err)
	}
	handler := &catalogFilterHandler{animeURL: target, client: upstream.Client(), seasonCache: map[string]int{}}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/catalogue?page=3", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", response.Code, response.Body.String())
	}

	var result catalogFilterResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.Page != 3 || result.TotalPages != 5 {
		t.Fatalf("page %d / %d, want 3 / 5", result.Page, result.TotalPages)
	}
	if want := []int{1, 2, 3, 4, 5}; !reflect.DeepEqual(result.Pages, want) {
		t.Fatalf("pages = %v, want %v", result.Pages, want)
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/catalogue?page=0", nil))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("page=0 status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}
