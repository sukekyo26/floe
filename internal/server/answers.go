package server

import (
	"net/http"
	"strconv"

	"floe/internal/ask"
	"floe/internal/store"
)

// Pick is the body of PUT /api/pages/{slug}/answers/{id}: the indexes of the options picked, from 0, none for a
// question answered by OK, the words written under Another answer ("" or left out for none: the answer is written
// whole, so they replace the words written before), and the version of the page they are options of, its last.
type Pick struct {
	Picked  []int  `json:"picked"`
	Text    string `json:"text"`
	Version int    `json:"version"`
}

// Said is the body of PUT /api/pages/{slug}/queries/{id}, what the reader asks back on a question, and of PUT
// /api/pages/{slug}/queries/{id}/reply, the agent's reply to it: the words, and the version of the page, its last.
type Said struct {
	Text    string `json:"text"`
	Version int    `json:"version"`
}

// Confirm is the body of PUT /api/pages/{slug}/confirmed: the version of the page whose answers the reader confirms,
// its last.
type Confirm struct {
	Version int `json:"version"`
}

// ReadAnswers is the body of PUT /api/pages/{slug}/answers-read: the version floe answers read the answers of, and
// their mark as it printed them (the answers' seen).
type ReadAnswers struct {
	Version int    `json:"version"`
	Seen    string `json:"seen"`
}

// readAnswers keeps that floe answers read the answers of the page slug, as ReadAnswers tells. Only floe answers asks
// it: the management page reads the answers without it. Its path is beside answers/{id}, as read may be a question's
// id.
func (s *Server) readAnswers(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !store.ValidSlug(slug) {
		notFound(w)
		return
	}
	in := decodeStrict[ReadAnswers](w, r, maxBody)
	if in == nil {
		return
	}
	if err := s.cfg.Store.ReadBy(slug, in.Version, in.Seen); err != nil {
		refuse(w, r, err)
		return
	}
	noContent(w)
}

// answers answers the questions the page slug asks, those of its last version, each with its answer, as Answers
// does: not found for no page.
// LIMIT: a pane open as the setting changes shows its button as before until it reads the answers again. Tell the
// pane of the change if that comes to mislead someone.
func (s *Server) answers(w http.ResponseWriter, r *http.Request) {
	got, err := s.cfg.Store.Answers(r.PathValue("slug"))
	if err != nil {
		refuse(w, r, err)
		return
	}
	sendJSON(w, http.StatusOK, got)
}

// confirm keeps that the reader confirmed the answers of the page slug, on the version Confirm names.
func (s *Server) confirm(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !store.ValidSlug(slug) {
		notFound(w)
		return
	}
	in := decodeStrict[Confirm](w, r, maxBody)
	if in == nil {
		return
	}
	if err := s.cfg.Store.Confirm(slug, in.Version); err != nil {
		refuse(w, r, err)
		return
	}
	noContent(w)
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
	drop(w, r, s.cfg.Store.Unanswer)
}

// unquery removes the query on the question id of the page slug, on its version ?version=, its last.
func (s *Server) unquery(w http.ResponseWriter, r *http.Request) {
	drop(w, r, s.cfg.Store.Unquery)
}

// drop removes by remove what the reader wrote on the question id of the page slug, on its version ?version=.
func drop(w http.ResponseWriter, r *http.Request, remove func(slug, id string, version int) error) {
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
	if err = remove(slug, id, version); err != nil {
		refuse(w, r, err)
		return
	}
	noContent(w)
}

// query keeps what the reader asks back on the question id of the page slug.
func (s *Server) query(w http.ResponseWriter, r *http.Request) {
	say(w, r, s.cfg.Store.Query)
}

// reply keeps the agent's reply to what the reader asked back on the question id of the page slug.
func (s *Server) reply(w http.ResponseWriter, r *http.Request) {
	say(w, r, s.cfg.Store.Reply)
}

// say keeps by keep the words of r's body (Said) on the question id of the page slug, and answers the query kept.
func say(w http.ResponseWriter, r *http.Request, keep func(slug, id, text string, version int) (ask.Query, error)) {
	slug, id := r.PathValue("slug"), r.PathValue("id")
	if !store.ValidSlug(slug) {
		notFound(w)
		return
	}
	in := decodeStrict[Said](w, r, maxBody)
	if in == nil {
		return
	}
	got, err := keep(slug, id, in.Text, in.Version)
	if err != nil {
		refuse(w, r, err)
		return
	}
	sendJSON(w, http.StatusOK, got)
}

// Commented is the body of POST /api/pages/{slug}/comments: the pointer of the place commented on, as the page's
// data-floe-at holds it, the words, and the version of the page, its last.
type Commented struct {
	Pointer string `json:"pointer"`
	Text    string `json:"text"`
	Version int    `json:"version"`
}

// comment keeps the reader's comment Commented on the page slug, and answers it.
func (s *Server) comment(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !store.ValidSlug(slug) {
		notFound(w)
		return
	}
	in := decodeStrict[Commented](w, r, maxBody)
	if in == nil {
		return
	}
	got, err := s.cfg.Store.Comment(slug, in.Pointer, in.Text, in.Version)
	if err != nil {
		refuse(w, r, err)
		return
	}
	sendJSON(w, http.StatusOK, got)
}

// uncomment removes the comment id of the page slug, on its version ?version=, its last.
func (s *Server) uncomment(w http.ResponseWriter, r *http.Request) {
	drop(w, r, s.cfg.Store.Uncomment)
}

// replyComment keeps the agent's reply (Said) to the comment id of the page slug, and answers the comment.
func (s *Server) replyComment(w http.ResponseWriter, r *http.Request) {
	slug, id := r.PathValue("slug"), r.PathValue("id")
	if !store.ValidSlug(slug) {
		notFound(w)
		return
	}
	in := decodeStrict[Said](w, r, maxBody)
	if in == nil {
		return
	}
	got, err := s.cfg.Store.ReplyComment(slug, id, in.Text, in.Version)
	if err != nil {
		refuse(w, r, err)
		return
	}
	sendJSON(w, http.StatusOK, got)
}

// place answers the place ?pointer= of the last version of the page slug, as the management page shows it before a
// comment is sent: not found for a place its table has not.
func (s *Server) place(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !store.ValidSlug(slug) {
		notFound(w)
		return
	}
	got, err := s.cfg.Store.Place(slug, r.URL.Query().Get("pointer"))
	if err != nil {
		refuse(w, r, err)
		return
	}
	sendJSON(w, http.StatusOK, got)
}
