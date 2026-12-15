package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

type Booking struct {
	ID       int       `json:"id"`
	Owner    string    `json:"owner"`
	Vehicle  string    `json:"vehicle"`
	Service  string    `json:"service"`
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	Status   string    `json:"status"`
	Mechanic string    `json:"mechanic"`
}
type App struct {
	mu       sync.Mutex
	rows     []Booking
	sessions map[string]string
	path     string
	now      func() time.Time
}

var roles = map[string]string{"customer": "Customer", "customer2": "Customer", "admin": "Admin", "mechanic": "Mechanic"}
var vehicles = map[string]string{"customer": "Hyundai Sonata", "customer2": "Toyota Camry"}
var durations = map[string]time.Duration{"Oil change": 45 * time.Minute, "Diagnostics": 60 * time.Minute}
var kz = time.FixedZone("UTC+5", 5*3600)

func newApp(path string) (*App, error) {
	a := &App{path: path, sessions: map[string]string{}, now: time.Now, rows: []Booking{}}
	b, e := os.ReadFile(path)
	if e == nil {
		if e = json.Unmarshal(b, &a.rows); e != nil {
			return nil, e
		}
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	return a, nil
}
func (a *App) save(rows []Booking) error {
	if a.path != "" {
		b, e := json.MarshalIndent(rows, "", "  ")
		if e != nil {
			return e
		}
		f, e := os.CreateTemp(filepath.Dir(a.path), "bookings-*.tmp")
		if e != nil {
			return e
		}
		defer os.Remove(f.Name())
		if _, e = f.Write(b); e != nil {
			f.Close()
			return e
		}
		if e = f.Sync(); e != nil {
			f.Close()
			return e
		}
		if e = f.Close(); e != nil {
			return e
		}
		if e = os.Rename(f.Name(), a.path); e != nil {
			return e
		}
	}
	a.rows = rows
	return nil
}
func reserved(b Booking) bool { return b.Status != "Cancelled" && b.Status != "Completed" }
func (a *App) available(start, end time.Time) bool {
	s, e := start.In(kz), end.In(kz)
	if start.Before(a.now()) || s.Minute()%15 != 0 || s.Second() != 0 || s.Nanosecond() != 0 || s.YearDay() != e.YearDay() || s.Year() != e.Year() || s.Hour() < 9 || e.Hour()*60+e.Minute() > 18*60 || s.Hour()*60+s.Minute() < 13*60 && e.Hour()*60+e.Minute() > 12*60 {
		return false
	}
	for _, b := range a.rows {
		if reserved(b) && start.Before(b.End) && b.Start.Before(end) {
			return false
		}
	}
	return true
}
func (a *App) create(user, service string, start time.Time) (Booking, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, ok := durations[service]
	if roles[user] != "Customer" || !ok {
		return Booking{}, errors.New("invalid role or service")
	}
	end := start.Add(d)
	if !a.available(start, end) {
		return Booking{}, errors.New("slot unavailable or overlapping")
	}
	b := Booking{len(a.rows) + 1, user, vehicles[user], service, start.UTC(), end.UTC(), "Pending", "mechanic"}
	rows := append(append([]Booking{}, a.rows...), b)
	return b, a.save(rows)
}
func (a *App) transition(user string, id int, action string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	rows := append([]Booking{}, a.rows...)
	for i, b := range rows {
		if b.ID != id {
			continue
		}
		next := ""
		switch action {
		case "confirm":
			if roles[user] == "Admin" && b.Status == "Pending" {
				next = "Confirmed"
			}
		case "start":
			if user == b.Mechanic && b.Status == "Confirmed" {
				next = "In Progress"
			}
		case "complete":
			if user == b.Mechanic && b.Status == "In Progress" {
				next = "Completed"
			}
		case "cancel":
			if user == b.Owner && (b.Status == "Pending" || b.Status == "Confirmed") && b.Start.Sub(a.now()) >= 2*time.Hour {
				next = "Cancelled"
			}
		}
		if next == "" {
			return errors.New("not authorized, invalid transition or cancellation window")
		}
		rows[i].Status = next
		return a.save(rows)
	}
	return errors.New("booking not found")
}
func (a *App) visible(user string) []Booking {
	a.mu.Lock()
	defer a.mu.Unlock()
	r := []Booking{}
	for _, b := range a.rows {
		if roles[user] == "Admin" || b.Owner == user || b.Mechanic == user {
			r = append(r, b)
		}
	}
	return r
}
func (a *App) user(r *http.Request) string {
	c, e := r.Cookie("demo_session")
	if e != nil {
		return ""
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sessions[c.Value]
}
func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func (a *App) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" && r.Method == "GET" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
		return
	}
	if r.URL.Path == "/api/login" && r.Method == "POST" {
		var q struct{ User, Password string }
		if json.NewDecoder(r.Body).Decode(&q) != nil || roles[q.User] == "" || q.Password != "demo-only" {
			send(w, 401, map[string]string{"error": "Invalid demo credentials"})
			return
		}
		b := make([]byte, 24)
		if _, e := rand.Read(b); e != nil {
			send(w, 500, nil)
			return
		}
		token := hex.EncodeToString(b)
		a.mu.Lock()
		a.sessions[token] = q.User
		a.mu.Unlock()
		http.SetCookie(w, &http.Cookie{Name: "demo_session", Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		send(w, 200, map[string]string{"user": q.User, "role": roles[q.User]})
		return
	}
	user := a.user(r)
	if user == "" {
		send(w, 401, map[string]string{"error": "Log in first"})
		return
	}
	switch {
	case r.URL.Path == "/api/bookings" && r.Method == "GET":
		send(w, 200, a.visible(user))
	case r.URL.Path == "/api/slots" && r.Method == "GET":
		d, ok := durations[r.URL.Query().Get("service")]
		date, e := time.ParseInLocation("2006-01-02", r.URL.Query().Get("date"), kz)
		if !ok || e != nil || roles[user] != "Customer" {
			send(w, 400, map[string]string{"error": "Invalid date, service or role"})
			return
		}
		a.mu.Lock()
		slots := []string{}
		for i := 9 * 60; i < 18*60; i += 15 {
			s := date.Add(time.Duration(i) * time.Minute)
			if a.available(s, s.Add(d)) {
				slots = append(slots, s.Format(time.RFC3339))
			}
		}
		a.mu.Unlock()
		send(w, 200, slots)
	case r.URL.Path == "/api/bookings" && r.Method == "POST":
		var q struct {
			Service string
			Start   time.Time
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			send(w, 400, nil)
			return
		}
		if roles[user] != "Customer" {
			send(w, 403, map[string]string{"error": "Customer role required"})
			return
		}
		b, e := a.create(user, q.Service, q.Start)
		if e != nil {
			send(w, 409, map[string]string{"error": e.Error()})
			return
		}
		send(w, 201, b)
	case r.URL.Path == "/api/transition" && r.Method == "POST":
		var q struct {
			ID     int
			Action string
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			send(w, 400, nil)
			return
		}
		if e := a.transition(user, q.ID, q.Action); e != nil {
			send(w, 409, map[string]string{"error": e.Error()})
			return
		}
		send(w, 200, map[string]string{"status": "updated"})
	default:
		send(w, 404, nil)
	}
}
func main() {
	path := os.Getenv("DEMO_DATA")
	if strings.TrimSpace(path) == "" {
		path = "bookings.json"
	}
	a, e := newApp(path)
	if e != nil {
		log.Fatal(e)
	}
	fmt.Println("Local demonstration: http://127.0.0.1:8080 (demo-only credentials)")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", http.HandlerFunc(a.serve)))
}
