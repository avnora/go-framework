package core

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

type Context struct {
	W      http.ResponseWriter
	R      *http.Request
	Params []string
}

func (c *Context) JSON(status int, data any) {
	c.W.Header().Set("Content-Type", "application/json")
	c.W.WriteHeader(status)
	_ = json.NewEncoder(c.W).Encode(data)
}

func (c *Context) Text(status int, body string) {
	c.W.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.W.WriteHeader(status)
	_, _ = c.W.Write([]byte(body))
}

type HandlerFunc func(*Context)
type MiddlewareFunc func(*Context, func())

type routeEntry struct {
	method  string
	pattern string
	regex   *regexp.Regexp
	handler HandlerFunc
	mws     []MiddlewareFunc
}

type Router struct {
	routes   []routeEntry
	named    map[string]string
	globalMw []MiddlewareFunc
}

func NewRouter() *Router {
	return &Router{named: map[string]string{}}
}

func (rt *Router) Use(mw MiddlewareFunc) {
	rt.globalMw = append(rt.globalMw, mw)
}

func (rt *Router) add(method, path string, handler HandlerFunc, mws ...MiddlewareFunc) *Router {
	var rx *regexp.Regexp
	if strings.Contains(path, "{") {
		expr := "^" + regexp.MustCompile(`\{[a-zA-Z0-9_]+\}`).ReplaceAllString(path, `([a-zA-Z0-9-_]+)`) + "$"
		rx = regexp.MustCompile(expr)
	}
	rt.routes = append(rt.routes, routeEntry{method: method, pattern: path, regex: rx, handler: handler, mws: mws})
	return rt
}

func (rt *Router) Get(p string, h HandlerFunc, mws ...MiddlewareFunc) *Router { return rt.add("GET", p, h, mws...) }
func (rt *Router) Post(p string, h HandlerFunc, mws ...MiddlewareFunc) *Router { return rt.add("POST", p, h, mws...) }
func (rt *Router) Put(p string, h HandlerFunc, mws ...MiddlewareFunc) *Router { return rt.add("PUT", p, h, mws...) }
func (rt *Router) Delete(p string, h HandlerFunc, mws ...MiddlewareFunc) *Router { return rt.add("DELETE", p, h, mws...) }

func (rt *Router) Name(name string) *Router {
	if len(rt.routes) > 0 {
		rt.named[name] = rt.routes[len(rt.routes)-1].pattern
	}
	return rt
}

func (rt *Router) Route(name string, params map[string]string) string {
	p := rt.named[name]
	for k, v := range params {
		p = strings.ReplaceAll(p, "{"+k+"}", v)
	}
	return p
}

func (rt *Router) Routes() []routeEntry {
	return rt.routes
}

func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

	for _, entry := range rt.routes {
		if entry.method != r.Method {
			continue
		}
		var params []string
		matched := entry.pattern == r.URL.Path
		if !matched && entry.regex != nil {
			if m := entry.regex.FindStringSubmatch(r.URL.Path); m != nil {
				matched = true
				params = m[1:]
			}
		}
		if matched {
			ctx := &Context{W: w, R: r, Params: params}
			chain := append(append([]MiddlewareFunc{}, rt.globalMw...), entry.mws...)
			idx := 0
			var next func()
			next = func() {
				if idx < len(chain) {
					mw := chain[idx]
					idx++
					mw(ctx, next)
					return
				}
				entry.handler(ctx)
			}
			next()
			return
		}
	}

	(&Context{W: w, R: r}).JSON(http.StatusNotFound, map[string]string{"message": "Not Found"})
}
