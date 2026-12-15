package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func setup(t *testing.T) *App {
	t.Helper()
	a, e := newApp(filepath.Join(t.TempDir(), "data.json"))
	if e != nil {
		t.Fatal(e)
	}
	a.now = func() time.Time { return time.Date(2026, 12, 15, 8, 0, 0, 0, kz) }
	return a
}
func slot(h, m int) time.Time { return time.Date(2026, 12, 16, h, m, 0, 0, kz) }
func TestConcurrentOverlap(t *testing.T) {
	a := setup(t)
	var wg sync.WaitGroup
	ch := make(chan error, 2)
	for _, u := range []string{"customer", "customer2"} {
		wg.Add(1)
		go func(user string) { defer wg.Done(); _, e := a.create(user, "Oil change", slot(10, 0)); ch <- e }(u)
	}
	wg.Wait()
	close(ch)
	n := 0
	for e := range ch {
		if e == nil {
			n++
		}
	}
	if n != 1 || len(a.rows) != 1 {
		t.Fatalf("expected one success, got %d", n)
	}
}
func TestBookingBoundaries(t *testing.T) {
	a := setup(t)
	if _, e := a.create("customer", "Diagnostics", slot(11, 30)); e == nil {
		t.Fatal("break overlap")
	}
	if _, e := a.create("customer", "Oil change", slot(10, 0)); e != nil {
		t.Fatal(e)
	}
	if _, e := a.create("customer2", "Oil change", slot(10, 15)); e == nil {
		t.Fatal("overlap accepted")
	}
	if _, e := a.create("customer2", "Oil change", slot(10, 45)); e != nil {
		t.Fatal(e)
	}
}
func TestWorkflowAndOwnership(t *testing.T) {
	a := setup(t)
	b, e := a.create("customer", "Oil change", slot(10, 0))
	if e != nil {
		t.Fatal(e)
	}
	if len(a.visible("customer2")) != 0 {
		t.Fatal("data leak")
	}
	if a.transition("customer2", b.ID, "cancel") == nil || a.transition("mechanic", b.ID, "complete") == nil || a.transition("customer", b.ID, "confirm") == nil {
		t.Fatal("unauthorized transition")
	}
	for _, x := range [][2]string{{"admin", "confirm"}, {"mechanic", "start"}, {"mechanic", "complete"}} {
		if e := a.transition(x[0], b.ID, x[1]); e != nil {
			t.Fatal(e)
		}
	}
	if a.visible("customer")[0].Status != "Completed" || a.transition("customer", b.ID, "cancel") == nil {
		t.Fatal("terminal state incorrect")
	}
	reloaded, e := newApp(a.path)
	if e != nil || len(reloaded.rows) != 1 || reloaded.rows[0].Status != "Completed" {
		t.Fatal("persistence failed")
	}
}
func TestCancellationReleasesCapacity(t *testing.T) {
	a := setup(t)
	b, e := a.create("customer", "Oil change", slot(10, 0))
	if e != nil {
		t.Fatal(e)
	}
	if e = a.transition("customer", b.ID, "cancel"); e != nil {
		t.Fatal(e)
	}
	if _, e = a.create("customer2", "Oil change", slot(10, 0)); e != nil {
		t.Fatal(e)
	}
}
func TestHTTPAuth(t *testing.T) {
	a := setup(t)
	r := httptest.NewRequest("GET", "/api/bookings", nil)
	w := httptest.NewRecorder()
	a.serve(w, r)
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
	r = httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"user":"admin","password":"demo-only"}`))
	w = httptest.NewRecorder()
	a.serve(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	c := w.Result().Cookies()[0]
	r = httptest.NewRequest("POST", "/api/bookings", strings.NewReader(`{"service":"Oil change","start":"2026-12-16T10:00:00+05:00"}`))
	r.AddCookie(c)
	w = httptest.NewRecorder()
	a.serve(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatal(w.Code)
	}
}
