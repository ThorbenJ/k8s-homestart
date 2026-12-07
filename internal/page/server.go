package page

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
	"strings"
)

//go:embed page.html
var pageFS embed.FS

var pageTmpl = template.Must(template.ParseFS(pageFS, "page.html"))

// Server serves the start page and CA files from a live store.
type Server struct {
	cfg   Config
	store *store
}

func newServer(cfg Config, st *store) *Server {
	return &Server{cfg: cfg, store: st}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /{$}", s.root)
	mux.HandleFunc("GET /internal", s.internal)
	mux.HandleFunc("GET /public", s.public)
	mux.HandleFunc("GET /trust", s.trust)
	mux.HandleFunc("GET /ca/{id}", s.caFile)
	return mux
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (s *Server) root(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, s.cfg.firstPath(), http.StatusFound)
}

func (s *Server) internal(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.LAN.Enabled {
		http.NotFound(w, r)
		return
	}
	s.renderList(w, r, "internal", s.cfg.LAN.Filter)
}

func (s *Server) public(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.Public.Enabled {
		http.NotFound(w, r)
		return
	}
	s.renderList(w, r, "public", s.cfg.Public.Filter)
}

func (s *Server) trust(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.TrustOn {
		http.NotFound(w, r)
		return
	}
	s.render(w, pageData{
		Tabs:  s.cfg.tabs("trust"),
		Kind:  "trust",
		CAs:   s.store.caCards(),
		Title: s.cfg.TrustLabel,
	})
}

func (s *Server) renderList(w http.ResponseWriter, r *http.Request, kind string, f Filter) {
	skip := r.Host
	if h, _, ok := strings.Cut(skip, ":"); ok {
		skip = h
	}
	label := s.cfg.LAN.Label
	if kind == "public" {
		label = s.cfg.Public.Label
	}
	s.render(w, pageData{
		Tabs:     s.cfg.tabs(kind),
		Kind:     kind,
		Title:    label,
		Services: s.store.listServices(f, skip),
	})
}

func (s *Server) render(w http.ResponseWriter, data pageData) {
	var buf bytes.Buffer
	if err := pageTmpl.ExecuteTemplate(&buf, "page.html", data); err != nil {
		log.Printf("template: %v", err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}

type pageData struct {
	Tabs     []tabLink
	Kind     string
	Title    string
	Services []Service
	CAs      []caCard
}

func (s *Server) caFile(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("id")
	var kind string
	switch {
	case strings.HasSuffix(file, ".mobileconfig"):
		kind = "mobile"
		file = strings.TrimSuffix(file, ".mobileconfig")
	case strings.HasSuffix(file, ".cer"):
		kind = "der"
		file = strings.TrimSuffix(file, ".cer")
	case strings.HasSuffix(file, ".crt"):
		kind = "pem"
		file = strings.TrimSuffix(file, ".crt")
	default:
		http.NotFound(w, r)
		return
	}
	ca, errMsg, ok := s.store.caByID(file)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if errMsg != "" {
		http.Error(w, errMsg, http.StatusServiceUnavailable)
		return
	}
	switch kind {
	case "pem":
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Header().Set("Content-Disposition", `attachment; filename="`+file+`.crt"`)
		_, _ = w.Write(ca.PEM)
	case "der":
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Header().Set("Content-Disposition", `attachment; filename="`+file+`.cer"`)
		_, _ = w.Write(ca.DER)
	case "mobile":
		w.Header().Set("Content-Type", "application/x-apple-aspen-config")
		w.Header().Set("Content-Disposition", `attachment; filename="`+file+`.mobileconfig"`)
		_, _ = w.Write(mobileconfig(ca.DER))
	}
}
