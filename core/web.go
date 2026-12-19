package core

import (
	"compress/gzip"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

func (c *Context) Query(key, def string) string {
	v := c.R.URL.Query().Get(key)
	if v == "" {
		return def
	}
	return v
}

func (c *Context) Header(key, val string) *Context {
	c.W.Header().Set(key, val)
	return c
}

func (c *Context) Status(code int) *Context {
	c.W.WriteHeader(code)
	return c
}

func (c *Context) Redirect(location string, code int) {
	http.Redirect(c.W, c.R, location, code)
}

func (c *Context) HTML(status int, body string) {
	c.W.Header().Set("Content-Type", "text/html; charset=utf-8")
	c.W.WriteHeader(status)
	_, _ = c.W.Write([]byte(body))
}

func (c *Context) BindJSON(dst any) error {
	defer c.R.Body.Close()
	return json.NewDecoder(c.R.Body).Decode(dst)
}

func (c *Context) SetCookie(name, val string, maxAge int, httpOnly bool) {
	http.SetCookie(c.W, &http.Cookie{
		Name:     name,
		Value:    val,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: httpOnly,
		SameSite: http.SameSiteLaxMode,
	})
}

func (c *Context) GetCookie(name string) string {
	ck, err := c.R.Cookie(name)
	if err != nil {
		return ""
	}
	return ck.Value
}

func (c *Context) IP() string {
	if fwd := c.R.Header.Get("X-Forwarded-For"); fwd != "" {
		return strings.TrimSpace(strings.Split(fwd, ",")[0])
	}
	return c.R.RemoteAddr
}

type SeoMeta struct {
	Title       string
	Description string
	Canonical   string
	OGImage     string
}

func RenderHTML(title, body string, meta SeoMeta) string {
	t := html.EscapeString(title)
	d := html.EscapeString(meta.Description)
	return fmt.Sprintf(`<!DOCTYPE html><html><head><meta charset="utf-8"><title>%s</title><meta name="description" content="%s"><meta property="og:title" content="%s"></head><body>%s</body></html>`, t, d, t, body)
}

func SitemapXML(rt *Router, baseURL string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	base := strings.TrimRight(baseURL, "/")
	for _, r := range rt.Routes() {
		if r.method == "GET" && !strings.Contains(r.pattern, "{") {
			b.WriteString(fmt.Sprintf("<url><loc>%s%s</loc></url>", base, r.pattern))
		}
	}
	b.WriteString("</urlset>")
	return b.String()
}

func RobotsTxt(sitemap string) string {
	return fmt.Sprintf("User-agent: *\nAllow: /\nSitemap: %s\n", sitemap)
}

func MarkdownToHTML(md string) string {
	lines := strings.Split(md, "\n")
	for i, l := range lines {
		switch {
		case strings.HasPrefix(l, "### "):
			lines[i] = "<h3>" + html.EscapeString(strings.TrimPrefix(l, "### ")) + "</h3>"
		case strings.HasPrefix(l, "## "):
			lines[i] = "<h2>" + html.EscapeString(strings.TrimPrefix(l, "## ")) + "</h2>"
		case strings.HasPrefix(l, "# "):
			lines[i] = "<h1>" + html.EscapeString(strings.TrimPrefix(l, "# ")) + "</h1>"
		}
	}
	out := strings.Join(lines, "\n")
	out = regexp.MustCompile(`\*\*(.+?)\*\*`).ReplaceAllString(out, "<strong>$1</strong>")
	out = regexp.MustCompile("`([^`]+)`").ReplaceAllString(out, "<code>$1</code>")
	return out
}

func SseFormat(event, data, id string) string {
	prefix := ""
	if id != "" {
		prefix = "id: " + id + "\n"
	}
	return fmt.Sprintf("%sevent: %s\ndata: %s\n\n", prefix, event, data)
}

type gzipRW struct {
	http.ResponseWriter
	gw io.Writer
}

func (g *gzipRW) Write(b []byte) (int, error) { return g.gw.Write(b) }

func GzipMiddleware(c *Context, next func()) {
	if !strings.Contains(c.R.Header.Get("Accept-Encoding"), "gzip") {
		next()
		return
	}
	c.W.Header().Set("Content-Encoding", "gzip")
	gz := gzip.NewWriter(c.W)
	defer gz.Close()
	orig := c.W
	c.W = &gzipRW{ResponseWriter: orig, gw: gz}
	next()
}

func CorsMiddleware(origin string) MiddlewareFunc {
	return func(c *Context, next func()) {
		c.W.Header().Set("Access-Control-Allow-Origin", origin)
		c.W.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		next()
	}
}

func RequestIDMiddleware(c *Context, next func()) {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	c.W.Header().Set("X-Request-ID", hex.EncodeToString(b))
	next()
}

func TimingMiddleware(c *Context, next func()) {
	start := time.Now()
	next()
	c.W.Header().Set("X-Avnora-Time", fmt.Sprintf("%.2fms", float64(time.Since(start).Microseconds())/1000.0))
}

func RecoveryMiddleware(c *Context, next func()) {
	defer func() {
		if r := recover(); r != nil {
			c.JSON(http.StatusInternalServerError, map[string]any{"message": fmt.Sprintf("panic recovered: %v", r)})
		}
	}()
	next()
}

type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]map[string]any
	flashes  map[string]map[string]any
}

func NewSessionStore() *SessionStore {
	return &SessionStore{sessions: map[string]map[string]any{}, flashes: map[string]map[string]any{}}
}

func (s *SessionStore) Create() string {
	id := RandomToken(16)
	s.mu.Lock()
	s.sessions[id] = map[string]any{}
	s.flashes[id] = map[string]any{}
	s.mu.Unlock()
	return id
}

func (s *SessionStore) Set(id, k string, v any) {
	s.mu.Lock()
	if s.sessions[id] != nil {
		s.sessions[id][k] = v
	}
	s.mu.Unlock()
}

func (s *SessionStore) Get(id, k string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m := s.sessions[id]
	if m == nil {
		return nil, false
	}
	v, ok := m[k]
	return v, ok
}

func (s *SessionStore) Flash(id, k string, v any) {
	s.mu.Lock()
	if s.flashes[id] != nil {
		s.flashes[id][k] = v
	}
	s.mu.Unlock()
}

func (s *SessionStore) PullFlash(id, k string) (any, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.flashes[id]
	if m == nil {
		return nil, false
	}
	v, ok := m[k]
	delete(m, k)
	return v, ok
}
