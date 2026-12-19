package core

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParity01RouterGlobalMiddlewareOrder(t *testing.T) {
	rt := NewRouter()
	var order []string
	rt.Use(func(c *Context, next func()) { order = append(order, "g1"); next() })
	rt.Use(func(c *Context, next func()) { order = append(order, "g2"); next() })
	rt.Get("/p", func(c *Context) { order = append(order, "h"); c.Text(200, "ok") },
		func(c *Context, next func()) { order = append(order, "r1"); next() })

	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/p", nil))
	if strings.Join(order, ",") != "g1,g2,r1,h" {
		t.Fatalf("unexpected order: %v", order)
	}
}

func TestParity02RouterMissingNamedRouteReturnsEmpty(t *testing.T) {
	rt := NewRouter()
	if got := rt.Route("unknown", nil); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestParity03ContextJSONStatusAndContentType(t *testing.T) {
	rt := NewRouter()
	rt.Post("/items", func(c *Context) { c.JSON(201, map[string]int{"id": 9}) })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("POST", "/items", nil))
	if rec.Code != 201 || rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected code/ct: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
}

func TestParity04ContextHTMLResponse(t *testing.T) {
	rt := NewRouter()
	rt.Get("/h", func(c *Context) { c.HTML(200, "<h1>AvnoraGo</h1>") })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/h", nil))
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Type"), "text/html") || rec.Body.String() != "<h1>AvnoraGo</h1>" {
		t.Fatalf("unexpected html response: %d %s", rec.Code, rec.Body.String())
	}
}

func TestParity05ContextQueryPresentAndDefault(t *testing.T) {
	rt := NewRouter()
	rt.Get("/q", func(c *Context) {
		c.Text(200, c.Query("page", "1")+"|"+c.Query("missing", "def"))
	})
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/q?page=5", nil))
	if rec.Body.String() != "5|def" {
		t.Fatalf("got %q", rec.Body.String())
	}
}

func TestParity06ContextHeaderChaining(t *testing.T) {
	rt := NewRouter()
	rt.Get("/hdr", func(c *Context) {
		c.Header("X-A", "1").Header("X-B", "2").Text(200, "ok")
	})
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/hdr", nil))
	if rec.Header().Get("X-A") != "1" || rec.Header().Get("X-B") != "2" {
		t.Fatalf("missing custom headers")
	}
}

func TestParity07ContextStatusChaining(t *testing.T) {
	rt := NewRouter()
	rt.Get("/st", func(c *Context) { c.Status(202) })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/st", nil))
	if rec.Code != 202 {
		t.Fatalf("expected 202, got %d", rec.Code)
	}
}

func TestParity08ContextRedirect(t *testing.T) {
	rt := NewRouter()
	rt.Get("/old", func(c *Context) { c.Redirect("/new", http.StatusFound) })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/old", nil))
	if rec.Code != 302 || rec.Header().Get("Location") != "/new" {
		t.Fatalf("expected 302 -> /new, got %d %s", rec.Code, rec.Header().Get("Location"))
	}
}

func TestParity09ContextBindJSONValid(t *testing.T) {
	rt := NewRouter()
	rt.Post("/bind", func(c *Context) {
		var body struct {
			Name string `json:"name"`
		}
		if err := c.BindJSON(&body); err != nil {
			c.Status(400)
			return
		}
		c.Text(200, body.Name)
	})
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("POST", "/bind", strings.NewReader(`{"name":"Avnora"}`)))
	if rec.Code != 200 || rec.Body.String() != "Avnora" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestParity10ContextBindJSONInvalidReturnsError(t *testing.T) {
	rt := NewRouter()
	rt.Post("/bind", func(c *Context) {
		var body map[string]any
		if err := c.BindJSON(&body); err != nil {
			c.Text(400, "bad")
			return
		}
		c.Text(200, "ok")
	})
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("POST", "/bind", strings.NewReader("{bad")))
	if rec.Code != 400 {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestParity11ContextSetCookieAndGetCookie(t *testing.T) {
	rt := NewRouter()
	rt.Get("/set", func(c *Context) { c.SetCookie("sid", "abc123", 3600, true); c.Text(200, "ok") })
	rt.Get("/get", func(c *Context) { c.Text(200, c.GetCookie("sid")+"|"+c.GetCookie("none")) })

	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/set", nil))
	if !strings.Contains(rec.Header().Get("Set-Cookie"), "sid=abc123") {
		t.Fatalf("cookie not set")
	}

	req := httptest.NewRequest("GET", "/get", nil)
	req.AddCookie(&http.Cookie{Name: "sid", Value: "abc123"})
	rec2 := httptest.NewRecorder()
	rt.ServeHTTP(rec2, req)
	if rec2.Body.String() != "abc123|" {
		t.Fatalf("got %q", rec2.Body.String())
	}
}

func TestParity12ContextIPForwardedAndRemote(t *testing.T) {
	rt := NewRouter()
	rt.Get("/ip", func(c *Context) { c.Text(200, c.IP()) })

	req1 := httptest.NewRequest("GET", "/ip", nil)
	req1.Header.Set("X-Forwarded-For", "10.0.0.1, 10.0.0.2")
	rec1 := httptest.NewRecorder()
	rt.ServeHTTP(rec1, req1)
	if rec1.Body.String() != "10.0.0.1" {
		t.Fatalf("got %q", rec1.Body.String())
	}

	req2 := httptest.NewRequest("GET", "/ip", nil)
	req2.RemoteAddr = "192.168.1.5:5000"
	rec2 := httptest.NewRecorder()
	rt.ServeHTTP(rec2, req2)
	if rec2.Body.String() != "192.168.1.5:5000" {
		t.Fatalf("got %q", rec2.Body.String())
	}
}

func TestParity13RouterMethodMismatchReturns404(t *testing.T) {
	rt := NewRouter()
	rt.Get("/only-get", func(c *Context) { c.Text(200, "ok") })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("POST", "/only-get", nil))
	if rec.Code != 404 {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestParity14RenderHTMLEscapesXSS(t *testing.T) {
	html := RenderHTML("<script>alert(1)</script>", "<p>hi</p>", SeoMeta{Description: `"quoted"`})
	if strings.Contains(html, "<script>") || !strings.Contains(html, "&lt;script&gt;") {
		t.Fatalf("XSS not escaped: %s", html)
	}
	if !strings.Contains(html, `content="&#34;quoted&#34;"`) {
		t.Fatalf("description not escaped: %s", html)
	}
}

func TestParity15SitemapXMLExcludesParamsAndPost(t *testing.T) {
	rt := NewRouter()
	rt.Get("/", func(c *Context) {})
	rt.Get("/about", func(c *Context) {})
	rt.Get("/users/{id}", func(c *Context) {})
	rt.Post("/submit", func(c *Context) {})

	xml := SitemapXML(rt, "https://avnora.dev/")
	if !strings.Contains(xml, "https://avnora.dev/about") {
		t.Fatalf("missing /about in %s", xml)
	}
	if strings.Contains(xml, "{id}") || strings.Contains(xml, "/submit") {
		t.Fatalf("unexpected route in sitemap: %s", xml)
	}
}

func TestParity16RobotsTxtFormat(t *testing.T) {
	txt := RobotsTxt("https://avnora.dev/sitemap.xml")
	if !strings.Contains(txt, "User-agent: *") || !strings.Contains(txt, "Sitemap: https://avnora.dev/sitemap.xml") {
		t.Fatalf("unexpected robots.txt: %s", txt)
	}
}

func TestParity17MarkdownToHTMLHeadingsAndInline(t *testing.T) {
	md := "# H1\n## H2\n### H3\n**bold** `code`"
	out := MarkdownToHTML(md)
	for _, want := range []string{"<h1>H1</h1>", "<h2>H2</h2>", "<h3>H3</h3>", "<strong>bold</strong>", "<code>code</code>"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
}

func TestParity18SseFormatWithAndWithoutID(t *testing.T) {
	withID := SseFormat("msg", "hello", "42")
	noID := SseFormat("ping", "{}", "")
	if !strings.HasPrefix(withID, "id: 42\nevent: msg\ndata: hello\n\n") {
		t.Fatalf("got %q", withID)
	}
	if strings.Contains(noID, "id:") || noID != "event: ping\ndata: {}\n\n" {
		t.Fatalf("got %q", noID)
	}
}

func TestParity19GzipMiddlewareCompressesWhenAccepted(t *testing.T) {
	rt := NewRouter()
	rt.Use(GzipMiddleware)
	rt.Get("/gz", func(c *Context) { c.Text(200, "hello compressed world") })

	req := httptest.NewRequest("GET", "/gz", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, req)
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzip header")
	}
	gr, err := gzip.NewReader(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(gr)
	_ = gr.Close()
	if string(b) != "hello compressed world" {
		t.Fatalf("decompressed mismatch: %q", string(b))
	}
}

func TestParity20GzipMiddlewareSkipsWithoutAcceptEncoding(t *testing.T) {
	rt := NewRouter()
	rt.Use(GzipMiddleware)
	rt.Get("/plain", func(c *Context) { c.Text(200, "plain") })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/plain", nil))
	if rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != "plain" {
		t.Fatalf("unexpected encoding/body")
	}
}

func TestParity21CorsMiddlewareSetsHeaders(t *testing.T) {
	rt := NewRouter()
	rt.Use(CorsMiddleware("https://app.avnora.dev"))
	rt.Get("/c", func(c *Context) { c.Text(200, "ok") })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/c", nil))
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://app.avnora.dev" {
		t.Fatalf("missing CORS origin")
	}
	if !strings.Contains(rec.Header().Get("Access-Control-Allow-Methods"), "DELETE") {
		t.Fatalf("missing CORS methods")
	}
}

func TestParity22RequestIDMiddlewareSetsHexHeader(t *testing.T) {
	rt := NewRouter()
	rt.Use(RequestIDMiddleware)
	rt.Get("/id", func(c *Context) { c.Text(200, "ok") })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/id", nil))
	if len(rec.Header().Get("X-Request-ID")) != 16 {
		t.Fatalf("expected 16-char hex id, got %q", rec.Header().Get("X-Request-ID"))
	}
}

func TestParity23TimingMiddlewareSetsAvnoraTime(t *testing.T) {
	rt := NewRouter()
	rt.Use(TimingMiddleware)
	rt.Get("/tm", func(c *Context) { c.Text(200, "ok") })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/tm", nil))
	if !strings.HasSuffix(rec.Header().Get("X-Avnora-Time"), "ms") {
		t.Fatalf("expected ms suffix, got %q", rec.Header().Get("X-Avnora-Time"))
	}
}

func TestParity24RecoveryMiddlewareCatchesPanic(t *testing.T) {
	rt := NewRouter()
	rt.Use(RecoveryMiddleware)
	rt.Get("/boom", func(c *Context) { panic("kaboom") })
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, httptest.NewRequest("GET", "/boom", nil))
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "kaboom") {
		t.Fatalf("expected 500 panic recovery, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestParity25SessionStoreSetGetAndMissing(t *testing.T) {
	ss := NewSessionStore()
	sid := ss.Create()
	ss.Set(sid, "user", "ada")
	v, ok := ss.Get(sid, "user")
	if !ok || v != "ada" {
		t.Fatalf("expected ada, got %v %v", v, ok)
	}
	if _, ok := ss.Get("bad-id", "user"); ok {
		t.Fatalf("expected false for unknown session")
	}
}

func TestParity26SessionStoreFlashAndPullFlash(t *testing.T) {
	ss := NewSessionStore()
	sid := ss.Create()
	ss.Flash(sid, "notice", "Saved")
	v, ok := ss.PullFlash(sid, "notice")
	if !ok || v != "Saved" {
		t.Fatalf("expected Saved, got %v %v", v, ok)
	}
	if _, ok := ss.PullFlash(sid, "notice"); ok {
		t.Fatalf("expected flash to be consumed")
	}
	if _, ok := ss.PullFlash("missing", "notice"); ok {
		t.Fatalf("expected false for missing session")
	}
}

func TestParity27CacheZeroTTLNeverExpires(t *testing.T) {
	c := NewCache()
	c.Put("forever", 123, 0)
	time.Sleep(15 * time.Millisecond)
	v, ok := c.Get("forever")
	if !ok || v != 123 {
		t.Fatalf("expected 123, got %v %v", v, ok)
	}
}

func TestParity28CacheOverwriteAndMissing(t *testing.T) {
	c := NewCache()
	if _, ok := c.Get("none"); ok {
		t.Fatalf("expected miss")
	}
	c.Put("k", "v1", time.Minute)
	c.Put("k", "v2", time.Minute)
	if v, _ := c.Get("k"); v != "v2" {
		t.Fatalf("expected v2, got %v", v)
	}
}

func TestParity29EventBusMultipleListenersAndEmpty(t *testing.T) {
	eb := NewEventBus()
	if n := eb.Dispatch("none", nil); n != 0 {
		t.Fatalf("expected 0, got %d", n)
	}
	sum := 0
	eb.Listen("add", func(p any) { sum += p.(int) })
	eb.Listen("add", func(p any) { sum += p.(int) * 2 })
	if n := eb.Dispatch("add", 5); n != 2 || sum != 15 {
		t.Fatalf("expected 2 listeners & sum=15, got %d %d", n, sum)
	}
}

func TestParity30HmacVerifyRejectsTamperedMsgAndSecret(t *testing.T) {
	sig := HmacSign("sec1", "hello")
	if HmacVerify("sec1", "tampered", sig) {
		t.Fatalf("should reject tampered message")
	}
	if HmacVerify("sec2", "hello", sig) {
		t.Fatalf("should reject wrong secret")
	}
}

func TestParity31EncryptAESGCMUniqueNonces(t *testing.T) {
	c1, err1 := EncryptAESGCM("same", "key")
	c2, err2 := EncryptAESGCM("same", "key")
	if err1 != nil || err2 != nil || c1 == c2 {
		t.Fatalf("expected distinct ciphertexts")
	}
}

func TestParity32DecryptAESGCMRejectsBadBase64AndShortData(t *testing.T) {
	if _, err := DecryptAESGCM("!!!", "key"); err == nil {
		t.Fatalf("expected base64 error")
	}
	if _, err := DecryptAESGCM("AAAA", "key"); err == nil {
		t.Fatalf("expected short ciphertext error")
	}
}

func TestParity33JwtVerifyRejectsTamperedAndMalformed(t *testing.T) {
	tok, err := JwtSignHS256(map[string]any{"sub": "1"}, "sec")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := JwtVerifyHS256("a.b", "sec"); err == nil {
		t.Fatalf("expected invalid format error")
	}
	if _, err := JwtVerifyHS256(tok+"x", "sec"); err == nil {
		t.Fatalf("expected invalid signature error")
	}
}

func TestParity34TotpCodeLengthAndRejectInvalid(t *testing.T) {
	code := TotpCode("JBSWY3DPEHPK3PXP", 12345)
	if len(code) != 6 {
		t.Fatalf("expected 6-digit code, got %q", code)
	}
	if TotpVerify("JBSWY3DPEHPK3PXP", "bad") {
		t.Fatalf("expected false for bad code")
	}
}

func TestParity35AuthStoreBearerPrefixAndUnknown(t *testing.T) {
	as := NewAuthStore()
	tok := as.CreateToken("u42")
	if uid, ok := as.UserFromToken("Bearer " + tok); !ok || uid != "u42" {
		t.Fatalf("expected u42, got %q %v", uid, ok)
	}
	if _, ok := as.UserFromToken("Bearer u42|wrong"); ok {
		t.Fatalf("expected false for wrong token")
	}
	if as.RevokeToken("u42|wrong") {
		t.Fatalf("expected false revoking unknown token")
	}
}

func TestParity36GateUndefinedAbilityReturnsFalse(t *testing.T) {
	g := NewGate()
	if g.Allows("missing", "admin") {
		t.Fatalf("expected false for undefined ability")
	}
}

func TestParity37ValidateSkipsOptionalEmptyFields(t *testing.T) {
	errs := Validate(map[string]string{"name": "Avnora"}, map[string]string{"name": "required", "bio": "min:10"})
	if len(errs) != 0 {
		t.Fatalf("expected no errors, got %v", errs)
	}
}

func TestParity38ValidateMaxAndNumericFloat(t *testing.T) {
	errs := Validate(map[string]string{"code": "abcdef", "price": "-12.5"}, map[string]string{"code": "max:5", "price": "numeric"})
	if len(errs["code"]) != 1 || len(errs["price"]) != 0 {
		t.Fatalf("unexpected errs: %v", errs)
	}
}

func TestParity39ValidateMultipleErrorsOnField(t *testing.T) {
	errs := Validate(map[string]string{"email": "x"}, map[string]string{"email": "email|min:5"})
	if len(errs["email"]) != 2 {
		t.Fatalf("expected 2 errors, got %v", errs)
	}
}

func TestParity40QueueFIFOOrderAndPendingCount(t *testing.T) {
	q := NewQueue()
	var out []string
	q.Push(func(p any) { out = append(out, p.(string)) }, "first")
	q.Push(func(p any) { out = append(out, p.(string)) }, "second")
	if q.PendingCount() != 2 {
		t.Fatalf("expected 2 pending")
	}
	q.WorkOnce()
	q.WorkOnce()
	if strings.Join(out, ",") != "first,second" || q.PendingCount() != 0 {
		t.Fatalf("unexpected queue order: %v", out)
	}
}

func TestParity41StorageOverwriteAndMissing(t *testing.T) {
	st := NewStorage()
	if _, ok := st.Get("missing"); ok {
		t.Fatalf("expected missing")
	}
	st.Put("a.txt", []byte("one"))
	st.Put("a.txt", []byte("two"))
	if d, ok := st.Get("a.txt"); !ok || string(d) != "two" {
		t.Fatalf("expected two, got %q", string(d))
	}
}

func TestParity42VerifySignedURLRejectsWrongSecretAndMalformed(t *testing.T) {
	u := CreateSignedURL("/dl", "sec1", 60)
	if VerifySignedURL(u, "sec2") {
		t.Fatalf("expected false for wrong secret")
	}
	if VerifySignedURL("://bad-url", "sec1") {
		t.Fatalf("expected false for malformed url")
	}
}

func TestParity43RateLimiterIsolatesKeys(t *testing.T) {
	rl := NewRateLimiter(1)
	if !rl.Allow("ip1") || rl.Allow("ip1") {
		t.Fatalf("ip1 limit failed")
	}
	if !rl.Allow("ip2") {
		t.Fatalf("ip2 should have independent quota")
	}
}

func TestParity44ContainerMissingAndOverwrite(t *testing.T) {
	c := NewContainer()
	if c.Make("none") != nil {
		t.Fatalf("expected nil for missing")
	}
	c.Bind("v", func() any { return 1 })
	c.Bind("v", func() any { return 2 })
	if c.Make("v") != 2 {
		t.Fatalf("expected 2")
	}
}

func TestParity45GenerateOpenAPIMultipleMethodsOnSamePath(t *testing.T) {
	rt := NewRouter()
	rt.Get("/users", func(c *Context) {})
	rt.Post("/users", func(c *Context) {})
	raw := GenerateOpenAPI(rt, "Users API")
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatal(err)
	}
	paths := doc["paths"].(map[string]any)["/users"].(map[string]any)
	if paths["get"] == nil || paths["post"] == nil {
		t.Fatalf("expected both get and post in OpenAPI: %v", paths)
	}
}

func TestParity46CircuitBreakerClosedToOpenToHalfOpenToClosed(t *testing.T) {
	cb := NewCircuitBreaker(1, 20*time.Millisecond)
	if cb.State() != "CLOSED" {
		t.Fatalf("expected CLOSED")
	}
	_ = cb.Exec(func() error { return errors.New("fail") })
	if cb.State() != "OPEN" {
		t.Fatalf("expected OPEN, got %s", cb.State())
	}
	if err := cb.Exec(func() error { return nil }); err == nil {
		t.Fatalf("expected open circuit error")
	}
	time.Sleep(25 * time.Millisecond)
	if err := cb.Exec(func() error { return nil }); err != nil {
		t.Fatalf("expected recovery, got %v", err)
	}
	if cb.State() != "CLOSED" {
		t.Fatalf("expected CLOSED after recovery, got %s", cb.State())
	}
}

func TestParity47LockManagerBusyAndRelease(t *testing.T) {
	lm := NewLockManager()
	var innerErr error
	err := lm.Run("job", func() {
		innerErr = lm.Run("job", func() {})
	})
	if err != nil || innerErr == nil {
		t.Fatalf("expected outer nil and inner busy error, got %v %v", err, innerErr)
	}
	if err := lm.Run("job", func() {}); err != nil {
		t.Fatalf("expected lock released, got %v", err)
	}
}

func TestParity48MetricsCountsRequestsAndErrors(t *testing.T) {
	m := NewMetrics()
	m.Record(false)
	m.Record(true)
	m.Record(false)
	prom := m.Prometheus()
	if !strings.Contains(prom, "avnorago_requests_total 3") || !strings.Contains(prom, "avnorago_errors_total 1") {
		t.Fatalf("unexpected prometheus output: %s", prom)
	}
}

func TestParity49MetricsZeroState(t *testing.T) {
	m := NewMetrics()
	if m.Prometheus() != "avnorago_requests_total 0\navnorago_errors_total 0\n" {
		t.Fatalf("unexpected zero metrics: %s", m.Prometheus())
	}
}

func TestParity50SearchIndexCaseInsensitiveAndNoMatch(t *testing.T) {
	si := NewSearchIndex()
	si.Add("1", "AvnoraGo Stdlib Router")
	si.Add("2", "AvnoraPHP Framework")
	if got := si.Search("  ROUTER "); len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("unexpected search results: %v", got)
	}
	if got := si.Search("python"); len(got) != 0 {
		t.Fatalf("expected 0 results, got %v", got)
	}
}

func TestParity51SlugHelper(t *testing.T) {
	if got := Slug("  Hello Avnora Go  "); got != "hello-go-framework" {
		t.Fatalf("got %q", got)
	}
}

func TestParity52ByteFormatBytes(t *testing.T) {
	if got := ByteFormat(512); got != "512 B" {
		t.Fatalf("got %q", got)
	}
}

func TestParity53ByteFormatKB(t *testing.T) {
	if got := ByteFormat(2048); got != "2.00 KB" {
		t.Fatalf("got %q", got)
	}
}

func TestParity54ByteFormatMB(t *testing.T) {
	if got := ByteFormat(5 * 1024 * 1024); got != "5.00 MB" {
		t.Fatalf("got %q", got)
	}
}

func TestParity55AvnoraGoFeaturesCatalogCount(t *testing.T) {
	if len(AvnoraGoFeatures()) < 152 {
		t.Fatalf("expected >= 152 features, got %d", len(AvnoraGoFeatures()))
	}
}

func TestParity56RouterRoutesReturnsRegisteredCount(t *testing.T) {
	rt := NewRouter()
	rt.Get("/a", func(c *Context) {})
	rt.Post("/b", func(c *Context) {})
	rt.Put("/c", func(c *Context) {})
	rt.Delete("/d", func(c *Context) {})
	if len(rt.Routes()) != 4 {
		t.Fatalf("expected 4 routes, got %d", len(rt.Routes()))
	}
}

func TestParity57RouterPutAndDeleteParams(t *testing.T) {
	rt := NewRouter()
	rt.Put("/items/{id}", func(c *Context) { c.Text(200, "put:"+c.Params[0]) })
	rt.Delete("/items/{id}", func(c *Context) { c.Text(200, "del:"+c.Params[0]) })

	rec1 := httptest.NewRecorder()
	rt.ServeHTTP(rec1, httptest.NewRequest("PUT", "/items/12", nil))
	rec2 := httptest.NewRecorder()
	rt.ServeHTTP(rec2, httptest.NewRequest("DELETE", "/items/34", nil))
	if rec1.Body.String() != "put:12" || rec2.Body.String() != "del:34" {
		t.Fatalf("got %q %q", rec1.Body.String(), rec2.Body.String())
	}
}

func TestParity58RouterNamedRouteWithParams(t *testing.T) {
	rt := NewRouter()
	rt.Get("/teams/{team}/members/{member}", func(c *Context) {}).Name("team.member")
	got := rt.Route("team.member", map[string]string{"team": "core", "member": "ada"})
	if got != "/teams/core/members/ada" {
		t.Fatalf("got %q", got)
	}
}

func TestParity59Sha256HexDeterministic(t *testing.T) {
	if Sha256Hex("avnora") != Sha256Hex("avnora") || Sha256Hex("avnora") == Sha256Hex("go") {
		t.Fatalf("sha256 determinism failed")
	}
}

func TestParity60RandomTokenUniqueness(t *testing.T) {
	if RandomToken(16) == RandomToken(16) {
		t.Fatalf("expected unique tokens")
	}
}

func TestParity61ValidateRequiredEmptyString(t *testing.T) {
	errs := Validate(map[string]string{"title": "   "}, map[string]string{"title": "required"})
	if len(errs["title"]) != 1 || errs["title"][0] != "required" {
		t.Fatalf("expected required error, got %v", errs)
	}
}

func TestParity62ValidateMinBoundary(t *testing.T) {
	if len(Validate(map[string]string{"p": "abc"}, map[string]string{"p": "min:3"})) != 0 {
		t.Fatalf("expected exact min length to pass")
	}
	if len(Validate(map[string]string{"p": "ab"}, map[string]string{"p": "min:3"})) != 1 {
		t.Fatalf("expected below min length to fail")
	}
}

func TestParity63ValidateInRulePass(t *testing.T) {
	errs := Validate(map[string]string{"role": "editor"}, map[string]string{"role": "in:admin,editor,user"})
	if len(errs) != 0 {
		t.Fatalf("expected pass, got %v", errs)
	}
}

func TestParity64JwtVerifyRejectsWrongSecret(t *testing.T) {
	tok, _ := JwtSignHS256(map[string]any{"role": "admin"}, "s1")
	if _, err := JwtVerifyHS256(tok, "s2"); err == nil {
		t.Fatalf("expected error for wrong secret")
	}
}

func TestParity65EncryptDecryptRoundTripEmptyString(t *testing.T) {
	enc, err := EncryptAESGCM("", "secret")
	if err != nil {
		t.Fatal(err)
	}
	dec, err := DecryptAESGCM(enc, "secret")
	if err != nil || dec != "" {
		t.Fatalf("expected empty string round-trip, got %q %v", dec, err)
	}
}

func TestParity66StorageDeleteIsIdempotent(t *testing.T) {
	st := NewStorage()
	st.Delete("nonexistent")
	st.Put("k", []byte("v"))
	st.Delete("k")
	st.Delete("k")
	if _, ok := st.Get("k"); ok {
		t.Fatalf("expected deleted")
	}
}

func TestParity67GateAllowsPassesAndDenies(t *testing.T) {
	g := NewGate()
	g.Define("deploy", func(u string) bool { return u == "devops" })
	if !g.Allows("deploy", "devops") || g.Allows("deploy", "guest") {
		t.Fatalf("gate check failed")
	}
}

func TestParity68CircuitBreakerHalfOpenFailureReopens(t *testing.T) {
	cb := NewCircuitBreaker(1, 15*time.Millisecond)
	_ = cb.Exec(func() error { return errors.New("e1") })
	time.Sleep(20 * time.Millisecond)
	_ = cb.Exec(func() error { return errors.New("e2") })
	if cb.State() != "OPEN" {
		t.Fatalf("expected OPEN after half-open failure, got %s", cb.State())
	}
}
