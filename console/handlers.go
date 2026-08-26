package console

import (
	"encoding/json"
	"net/http"

	"github.com/LYH2263/go-segment"
)

// Store is the subset of segment.Store used by the console.
type Store interface {
	StatsSnapshot() segment.Stats
	InspectDump() ([]byte, error)
}

// Handlers serves HTTP routes.
type Handlers struct {
	store Store
}

// NewHandlers creates route handlers.
func NewHandlers(store Store) *Handlers {
	return &Handlers{store: store}
}

// Register mounts routes on mux.
func (h *Handlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("/health", h.health)
	mux.HandleFunc("/api/stats", h.stats)
	mux.HandleFunc("/api/inspect", h.inspect)
	mux.Handle("/", http.FileServer(http.Dir("console/static")))
}

func (h *Handlers) health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (h *Handlers) stats(w http.ResponseWriter, _ *http.Request) {
	_ = json.NewEncoder(w).Encode(h.store.StatsSnapshot())
}

func (h *Handlers) inspect(w http.ResponseWriter, _ *http.Request) {
	b, err := h.store.InspectDump()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(b)
}
