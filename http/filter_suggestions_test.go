package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// getSuggestions calls the handler and decodes its response into a T.
func getSuggestions[T any](t *testing.T, url string) T {
	t.Helper()
	rr := httptest.NewRecorder()
	getFilterSuggestions(rr, httptest.NewRequest("GET", url, nil))

	if rr.Code != http.StatusOK {
		t.Errorf("%s: got status %v, want %v", url, rr.Code, http.StatusOK)
	}
	var response T
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("%s: could not unmarshal response body: %v", url, err)
	}
	return response
}

func TestHandleFilterSuggestions(t *testing.T) {
	// Without a term, or with an empty one, every entry is returned in full (for the help popup)
	for _, url := range []string{"/api/filters/suggestions", "/api/filters/suggestions?term="} {
		if got := getSuggestions[[]FilterSyntaxEntry](t, url); !reflect.DeepEqual(got, filterSyntaxEntries) {
			t.Errorf("%s: got %+v, want %+v", url, got, filterSyntaxEntries)
		}
	}

	// With a term, only the matching suggestions are returned (for live typing).
	// No match must give an empty array and not null, which would decode to a nil slice.
	for term, expected := range map[string][]string{"h": {"has:attachment"}, "xyz": {}} {
		url := "/api/filters/suggestions?term=" + term
		if got := getSuggestions[[]string](t, url); !reflect.DeepEqual(got, expected) {
			t.Errorf("%s: got %#v, want %#v", url, got, expected)
		}
	}
}
