package server

import (
	"net/http"
	"strconv"

	"floe/internal/store"
)

// Pick is the body of PUT /api/pages/{slug}/answers/{id}: the indexes of the options picked, from 0, none for a
// question answered by OK, the words written under Other ("" or left out for none: the answer is written whole, so
// they replace the words written before), and the version of the page they are options of, its last.
type Pick struct {
	Picked  []int  `json:"picked"`
	Text    string `json:"text"`
	Version int    `json:"version"`
}

// answers answers the questions the page slug asks, those of its last version, each with its answer: not found for
// no page.
func (s *Server) answers(w http.ResponseWriter, r *http.Request) {
	got, err := s.cfg.Store.Answers(r.PathValue("slug"))
	if err != nil {
		refuse(w, r, err)
		return
	}
	sendJSON(w, http.StatusOK, got)
}

// answer keeps the answer Pick to the question id of the page slug, and answers it.
func (s *Server) answer(w http.ResponseWriter, r *http.Request) {
	slug, id := r.PathValue("slug"), r.PathValue("id")
	if !store.ValidSlug(slug) {
		notFound(w)
		return
	}
	in := decodeStrict[Pick](w, r, maxBody)
	if in == nil {
		return
	}
	// A body without picked, or with null, would keep an answer of none over the one there.
	if in.Picked == nil {
		send(w, http.StatusBadRequest, "picked must be the list of the indexes picked, [] for none")
		return
	}
	got, err := s.cfg.Store.Answer(slug, id, in.Picked, in.Text, in.Version)
	if err != nil {
		refuse(w, r, err)
		return
	}
	sendJSON(w, http.StatusOK, got)
}

// unanswer removes the answer to the question id of the page slug, on its version ?version=, its last.
func (s *Server) unanswer(w http.ResponseWriter, r *http.Request) {
	slug, id := r.PathValue("slug"), r.PathValue("id")
	if !store.ValidSlug(slug) {
		notFound(w)
		return
	}
	version, err := strconv.Atoi(r.URL.Query().Get("version"))
	if err != nil {
		send(w, http.StatusBadRequest, "version must be the number of the page's last version")
		return
	}
	if err = s.cfg.Store.Unanswer(slug, id, version); err != nil {
		refuse(w, r, err)
		return
	}
	noContent(w)
}
