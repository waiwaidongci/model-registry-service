package httpx

import (
	"net/http/httptest"
	"testing"
)

func TestPaginationDefaults(t *testing.T) {
	r := httptest.NewRequest("GET", "/?page=-1&size=0", nil)
	page, size := Pagination(r)
	if page != 1 || size != 20 {
		t.Fatalf("got page=%d size=%d", page, size)
	}
}

func TestPageBoundsClampsStart(t *testing.T) {
	start, end := PageBounds(3, 3, 2)
	if start != 3 || end != 3 {
		t.Fatalf("got start=%d end=%d", start, end)
	}
}
