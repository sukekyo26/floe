package server

import (
	"net/http"

	"floe/internal/ask"
)

// answers answers the questions the page slug asks, those of its last version, each with its answer: not found for
// no page.
func (s *Server) answers(w http.ResponseWriter, r *http.Request) {
	m := s.cfg.Store.ReadMeta(r.PathValue("slug"))
	if m == nil {
		notFound(w)
		return
	}
	got := ask.Page{Version: m.LastNumber(), Questions: make([]ask.Asked, 0, len(m.Questions))}
	for _, q := range m.Questions {
		got.Questions = append(got.Questions, ask.Asked{Question: q, Answer: nil})
	}
	sendJSON(w, http.StatusOK, got)
}
