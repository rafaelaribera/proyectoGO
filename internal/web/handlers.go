package web

import (
    "html/template"
    "log"
    "net/http"
    "path/filepath"
)

type Handler struct {
    apiBase string
    tmpl    *template.Template
}

func NewHandler(apiBase string) *Handler {
    patterns := []string{
        "web/templates/layout.html",
        "web/templates/index.html",
        "web/templates/products.html",
        "web/templates/movements.html",
        "web/templates/partials/navbar.html",
    }
    t, err := template.ParseFiles(patterns...)
    if err != nil {
        log.Fatalf("parse templates: %v", err)
    }
    return &Handler{apiBase: apiBase, tmpl: t}
}

func (h *Handler) exec(w http.ResponseWriter, name string, data any) {
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    if err := h.tmpl.ExecuteTemplate(w, name, data); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
}

type pageData struct {
    Title   string
    APIBase string
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
    h.exec(w, "index.html", pageData{Title: "Home", APIBase: h.apiBase})
}

func (h *Handler) ProductsPage(w http.ResponseWriter, r *http.Request) {
    h.exec(w, "products.html", pageData{Title: "Products", APIBase: h.apiBase})
}

func (h *Handler) MovementsPage(w http.ResponseWriter, r *http.Request) {
    h.exec(w, "movements.html", pageData{Title: "Movements", APIBase: h.apiBase})
}

func base(name string) string {
    return filepath.Base(name)
}
