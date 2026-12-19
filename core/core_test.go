package core

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRouterNamedAndDynamicParams(t *testing.T) {
	rt := NewRouter()
	mwRan := false
	rt.Use(func(c *Context, next func()) { mwRan = true; next() })
	rt.Get("/users/{id}", func(c *Context) { c.JSON(http.StatusOK, map[string]string{"id": c.Params[0]}) }).Name("users.show")
	if got := rt.Route("users.show", map[string]string{"id": "42"}); got != "/users/42" {
		t.Fatalf("got %s", got)
	}
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/users/42", nil))
	if !mwRan || rec.Code != 200 {
		t.Fatalf("mw=%v code=%d", mwRan, rec.Code)
	}
}

func TestRouter404(t *testing.T) {
	rt := NewRouter()
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/missing", nil))
	if rec.Code != 404 {
		t.Fatalf("expected 404")
	}
}

func TestRouterPostPutDelete(t *testing.T) {
	rt := NewRouter()
	rt.Post("/x", func(c *Context) { c.Text(201, "post") })
	rt.Put("/x", func(c *Context) { c.Text(200, "put") })
	rt.Delete("/x", func(c *Context) { c.Text(200, "del") })
	for _, tc := range []struct {
		m string
		c int
	}{{"POST", 201}, {"PUT", 200}, {"DELETE", 200}} {
		rec := httptest.NewRecorder()
		rt.ServeHTTP(rec, httptest.NewRequest(tc.m, "/x", nil))
		if rec.Code != tc.c {
			t.Fatalf("%s code=%d", tc.m, rec.Code)
		}
	}
}

func TestRouterSecurityHeaders(t *testing.T) {
	rt := NewRouter()
	rt.Get("/", func(c *Context) { c.Text(200, "ok") })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Header().Get("X-Frame-Options") != "DENY" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing security headers")
	}
}

func TestRouterMultiParams(t *testing.T) {
	rt := NewRouter()
	rt.Get("/orgs/{org}/repos/{repo}", func(c *Context) { c.Text(200, c.Params[0]+":"+c.Params[1]) })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/orgs/avnora/repos/go", nil))
	if rec.Body.String() != "avnora:go" {
		t.Fatalf("got %s", rec.Body.String())
	}
}

func TestRouterRouteMiddleware(t *testing.T) {
	rt := NewRouter()
	rt.Get("/sec", func(c *Context) { c.Text(200, "ok") }, func(c *Context, next func()) {
		c.W.Header().Set("X-Route-Mw", "1")
		next()
	})
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/sec", nil))
	if rec.Header().Get("X-Route-Mw") != "1" {
		t.Fatalf("missing route middleware header")
	}
}

func TestCachePutAndGet(t *testing.T) {
	c := NewCache()
	c.Put("k", "v", time.Minute)
	if val, ok := c.Get("k"); !ok || val != "v" {
		t.Fatalf("cache miss")
	}
}

func TestCacheTTLExpiration(t *testing.T) {
	c := NewCache()
	c.Put("exp", "v", time.Millisecond)
	time.Sleep(15 * time.Millisecond)
	if _, ok := c.Get("exp"); ok {
		t.Fatalf("expected expired")
	}
}

func TestEventBusDispatch(t *testing.T) {
	bus := NewEventBus()
	fired := 0
	bus.Listen("ev", func(any) { fired++ })
	bus.Listen("ev", func(any) { fired++ })
	if n := bus.Dispatch("ev", nil); n != 2 || fired != 2 {
		t.Fatalf("expected 2")
	}
}

func TestSha256Hex(t *testing.T) {
	if len(Sha256Hex("avnora")) != 64 {
		t.Fatalf("invalid sha256 length")
	}
}

func TestHmacSignAndVerify(t *testing.T) {
	sig := HmacSign("sec", "msg")
	if !HmacVerify("sec", "msg", sig) || HmacVerify("sec", "tampered", sig) {
		t.Fatalf("hmac failed")
	}
}

func TestRandomTokenLength(t *testing.T) {
	if len(RandomToken(16)) != 32 {
		t.Fatalf("expected 32 hex chars")
	}
}

func TestEncryptAndDecryptAESGCM(t *testing.T) {
	c, err := EncryptAESGCM("avnora-secret", "passphrase")
	if err != nil {
		t.Fatal(err)
	}
	p, err := DecryptAESGCM(c, "passphrase")
	if err != nil || p != "avnora-secret" {
		t.Fatalf("decrypt failed: %v %s", err, p)
	}
}

func TestDecryptAESGCMRejectsWrongKey(t *testing.T) {
	c, _ := EncryptAESGCM("secret", "k1")
	if _, err := DecryptAESGCM(c, "k2"); err == nil {
		t.Fatalf("expected error on wrong key")
	}
}

func TestAuthStoreCreateVerifyRevoke(t *testing.T) {
	a := NewAuthStore()
	tok := a.CreateToken("u1")
	if uid, ok := a.UserFromToken("Bearer " + tok); !ok || uid != "u1" {
		t.Fatalf("auth verify failed")
	}
	if !a.RevokeToken(tok) {
		t.Fatalf("revoke failed")
	}
	if _, ok := a.UserFromToken(tok); ok {
		t.Fatalf("token still valid after revoke")
	}
}

func TestGateAllowsAndDenies(t *testing.T) {
	g := NewGate()
	g.Define("admin", func(u string) bool { return u == "root" })
	if !g.Allows("admin", "root") || g.Allows("admin", "guest") {
		t.Fatalf("gate failed")
	}
}

func TestValidateRequiredAndEmail(t *testing.T) {
	errs := Validate(map[string]string{"email": "bad"}, map[string]string{"email": "required|email", "name": "required"})
	if len(errs["email"]) == 0 || len(errs["name"]) == 0 {
		t.Fatalf("expected validation errors")
	}
}

func TestValidateMinMaxNumericIn(t *testing.T) {
	errs := Validate(map[string]string{"age": "25", "role": "admin", "code": "abcd"}, map[string]string{"age": "numeric", "role": "in:admin,user", "code": "min:3|max:6"})
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestValidateRejectsInvalidIn(t *testing.T) {
	errs := Validate(map[string]string{"role": "super"}, map[string]string{"role": "in:admin,user"})
	if len(errs["role"]) == 0 {
		t.Fatalf("expected in error")
	}
}

func TestQueuePushAndWorkOnce(t *testing.T) {
	q := NewQueue()
	got := ""
	q.Push(func(p any) { got = p.(string) }, "hello")
	if q.PendingCount() != 1 || !q.WorkOnce() || got != "hello" || q.PendingCount() != 0 {
		t.Fatalf("queue failed")
	}
}

func TestQueueWorkOnceEmpty(t *testing.T) {
	q := NewQueue()
	if q.WorkOnce() {
		t.Fatalf("expected false on empty queue")
	}
}

func TestStoragePutGetDelete(t *testing.T) {
	s := NewStorage()
	s.Put("a.txt", []byte("avnora"))
	if d, ok := s.Get("a.txt"); !ok || string(d) != "avnora" {
		t.Fatalf("storage get failed")
	}
	s.Delete("a.txt")
	if _, ok := s.Get("a.txt"); ok {
		t.Fatalf("expected deleted")
	}
}

func TestSignedURLCreateAndVerify(t *testing.T) {
	u := CreateSignedURL("/dl/1", "sec", 60)
	if !VerifySignedURL(u, "sec") || VerifySignedURL(u+"x", "sec") {
		t.Fatalf("signed url failed")
	}
}

func TestSignedURLExpired(t *testing.T) {
	u := CreateSignedURL("/dl/1", "sec", -5)
	if VerifySignedURL(u, "sec") {
		t.Fatalf("expected expired url to fail")
	}
}

func TestRateLimiterAllowAndBlock(t *testing.T) {
	rl := NewRateLimiter(2)
	if !rl.Allow("ip1") || !rl.Allow("ip1") || rl.Allow("ip1") {
		t.Fatalf("rate limiter failed")
	}
}

func TestContainerBindAndMake(t *testing.T) {
	c := NewContainer()
	c.Bind("svc", func() any { return "ok" })
	if c.Make("svc") != "ok" || c.Make("missing") != nil {
		t.Fatalf("container failed")
	}
}

func TestGenerateOpenAPI(t *testing.T) {
	rt := NewRouter()
	rt.Get("/health", func(c *Context) {})
	spec := GenerateOpenAPI(rt, "AvnoraGo")
	if !strings.Contains(spec, `"openapi":"3.0.3"`) || !strings.Contains(spec, "/health") {
		t.Fatalf("invalid openapi: %s", spec)
	}
}

func TestContextTextResponse(t *testing.T) {
	rt := NewRouter()
	rt.Get("/txt", func(c *Context) { c.Text(200, "plain") })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/txt", nil))
	if rec.Body.String() != "plain" {
		t.Fatalf("expected plain")
	}
}

func TestRoutesListCount(t *testing.T) {
	rt := NewRouter()
	rt.Get("/a", func(c *Context) {})
	rt.Post("/b", func(c *Context) {})
	if len(rt.Routes()) != 2 {
		t.Fatalf("expected 2 routes")
	}
}

func TestRoutePatternReplaceMultiple(t *testing.T) {
	rt := NewRouter()
	rt.Get("/u/{uid}/p/{pid}", func(c *Context) {}).Name("up")
	if got := rt.Route("up", map[string]string{"uid": "1", "pid": "2"}); got != "/u/1/p/2" {
		t.Fatalf("got %s", got)
	}
}

func TestJwtSignVerifyAndTotp(t *testing.T) {
	tok, err := JwtSignHS256(map[string]any{"sub": "u1"}, "sec")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := JwtVerifyHS256(tok, "sec")
	if err != nil || claims["sub"] != "u1" {
		t.Fatalf("jwt failed: %v", err)
	}
	code := TotpCode("JBSWY3DPEHPK3PXP", time.Now().Unix()/30)
	if !TotpVerify("JBSWY3DPEHPK3PXP", code) {
		t.Fatalf("totp verify failed")
	}
}

func TestWebEngineFeaturesAndCatalog(t *testing.T) {
	rt := NewRouter()
	rt.Use(RequestIDMiddleware)
	rt.Use(TimingMiddleware)
	rt.Use(RecoveryMiddleware)
	rt.Get("/panic", func(c *Context) { panic("boom") })
	rt.Get("/md", func(c *Context) { c.HTML(200, RenderHTML("Docs", MarkdownToHTML("# Hello **Avnora**"), SeoMeta{Description: "Go"})) })

	rec1 := httptest.NewRecorder()
	rt.ServeHTTP(rec1, httptest.NewRequest("GET", "/panic", nil))
	if rec1.Code != 500 || rec1.Header().Get("X-Request-ID") == "" {
		t.Fatalf("recovery/request-id failed: %d", rec1.Code)
	}

	rec2 := httptest.NewRecorder()
	rt.ServeHTTP(rec2, httptest.NewRequest("GET", "/md", nil))
	if !strings.Contains(rec2.Body.String(), "<h1>Hello <strong>Avnora</strong></h1>") {
		t.Fatalf("markdown/html failed: %s", rec2.Body.String())
	}

	sess := NewSessionStore()
	sid := sess.Create()
	sess.Flash(sid, "ok", "Saved")
	if v, ok := sess.PullFlash(sid, "ok"); !ok || v != "Saved" {
		t.Fatalf("flash failed")
	}

	cb := NewCircuitBreaker(2, time.Minute)
	_ = cb.Exec(func() error { return http.ErrServerClosed })
	_ = cb.Exec(func() error { return http.ErrServerClosed })
	if cb.State() != "OPEN" {
		t.Fatalf("expected OPEN circuit breaker")
	}

	idx := NewSearchIndex()
	idx.Add("1", "AvnoraGo beats Gin and Fiber")
	if len(idx.Search("fiber")) != 1 {
		t.Fatalf("search failed")
	}

	if len(AvnoraGoFeatures()) < 150 {
		t.Fatalf("expected 150+ features, got %d", len(AvnoraGoFeatures()))
	}
}
