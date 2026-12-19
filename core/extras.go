package core

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

func RandomToken(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func EncryptAESGCM(plaintext, secret string) (string, error) {
	k := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(k[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	_, _ = rand.Read(nonce)
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func DecryptAESGCM(payload, secret string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", err
	}
	k := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(k[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(raw) < ns {
		return "", errors.New("invalid ciphertext")
	}
	plain, err := gcm.Open(nil, raw[:ns], raw[ns:], nil)
	return string(plain), err
}

type AuthStore struct {
	mu     sync.RWMutex
	tokens map[string]string
}

func NewAuthStore() *AuthStore {
	return &AuthStore{tokens: map[string]string{}}
}

func (a *AuthStore) CreateToken(userID string) string {
	plain := RandomToken(16)
	h := Sha256Hex(plain)
	a.mu.Lock()
	a.tokens[h] = userID
	a.mu.Unlock()
	return userID + "|" + plain
}

func (a *AuthStore) UserFromToken(bearer string) (string, bool) {
	raw := strings.TrimPrefix(bearer, "Bearer ")
	if parts := strings.SplitN(raw, "|", 2); len(parts) == 2 {
		raw = parts[1]
	}
	a.mu.RLock()
	uid, ok := a.tokens[Sha256Hex(raw)]
	a.mu.RUnlock()
	return uid, ok
}

func (a *AuthStore) RevokeToken(bearer string) bool {
	raw := strings.TrimPrefix(bearer, "Bearer ")
	if parts := strings.SplitN(raw, "|", 2); len(parts) == 2 {
		raw = parts[1]
	}
	h := Sha256Hex(raw)
	a.mu.Lock()
	_, ok := a.tokens[h]
	delete(a.tokens, h)
	a.mu.Unlock()
	return ok
}

type Gate struct {
	abilities map[string]func(user string) bool
}

func NewGate() *Gate { return &Gate{abilities: map[string]func(string) bool{}} }
func (g *Gate) Define(name string, fn func(string) bool) { g.abilities[name] = fn }
func (g *Gate) Allows(name, user string) bool {
	fn, ok := g.abilities[name]
	return ok && fn(user)
}

var emailRx = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func Validate(data map[string]string, rules map[string]string) map[string][]string {
	errs := map[string][]string{}
	for field, ruleStr := range rules {
		val := data[field]
		empty := strings.TrimSpace(val) == ""
		parts := strings.Split(ruleStr, "|")
		hasReq := false
		for _, p := range parts {
			if p == "required" {
				hasReq = true
			}
		}
		if !hasReq && empty {
			continue
		}
		for _, rule := range parts {
			kv := strings.SplitN(rule, ":", 2)
			name := kv[0]
			param := ""
			if len(kv) == 2 {
				param = kv[1]
			}
			switch name {
			case "required":
				if empty {
					errs[field] = append(errs[field], "required")
				}
			case "email":
				if !emailRx.MatchString(val) {
					errs[field] = append(errs[field], "email")
				}
			case "min":
				n, _ := strconv.Atoi(param)
				if len(val) < n {
					errs[field] = append(errs[field], "min")
				}
			case "max":
				n, _ := strconv.Atoi(param)
				if len(val) > n {
					errs[field] = append(errs[field], "max")
				}
			case "numeric":
				if _, err := strconv.ParseFloat(val, 64); err != nil {
					errs[field] = append(errs[field], "numeric")
				}
			case "in":
				allowed := strings.Split(param, ",")
				found := false
				for _, a := range allowed {
					if a == val {
						found = true
					}
				}
				if !found {
					errs[field] = append(errs[field], "in")
				}
			}
		}
	}
	return errs
}

type Job struct {
	ID      int
	Fn      func(any)
	Payload any
}

type Queue struct {
	mu   sync.Mutex
	jobs []Job
	seq  int
}

func NewQueue() *Queue { return &Queue{} }
func (q *Queue) Push(fn func(any), payload any) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.seq++
	q.jobs = append(q.jobs, Job{ID: q.seq, Fn: fn, Payload: payload})
	return q.seq
}
func (q *Queue) PendingCount() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.jobs)
}
func (q *Queue) WorkOnce() bool {
	q.mu.Lock()
	if len(q.jobs) == 0 {
		q.mu.Unlock()
		return false
	}
	j := q.jobs[0]
	q.jobs = q.jobs[1:]
	q.mu.Unlock()
	j.Fn(j.Payload)
	return true
}

type Storage struct {
	mu    sync.RWMutex
	files map[string][]byte
}

func NewStorage() *Storage { return &Storage{files: map[string][]byte{}} }
func (s *Storage) Put(p string, data []byte) { s.mu.Lock(); s.files[p] = data; s.mu.Unlock() }
func (s *Storage) Get(p string) ([]byte, bool) { s.mu.RLock(); d, ok := s.files[p]; s.mu.RUnlock(); return d, ok }
func (s *Storage) Delete(p string) { s.mu.Lock(); delete(s.files, p); s.mu.Unlock() }

func CreateSignedURL(path, secret string, ttlSec int64) string {
	exp := time.Now().Unix() + ttlSec
	base := fmt.Sprintf("%s?expires=%d", path, exp)
	sig := HmacSign(secret, base)
	return fmt.Sprintf("%s&signature=%s", base, sig)
}

func VerifySignedURL(rawURL, secret string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	q := u.Query()
	exp, err := strconv.ParseInt(q.Get("expires"), 10, 64)
	if err != nil || exp < time.Now().Unix() {
		return false
	}
	sig := q.Get("signature")
	base := fmt.Sprintf("%s?expires=%d", u.Path, exp)
	return HmacVerify(secret, base, sig)
}

type RateLimiter struct {
	mu   sync.Mutex
	max  int
	hits map[string]int
}

func NewRateLimiter(max int) *RateLimiter { return &RateLimiter{max: max, hits: map[string]int{}} }
func (r *RateLimiter) Allow(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hits[key]++
	return r.hits[key] <= r.max
}

type Container struct {
	bindings map[string]func() any
}

func NewContainer() *Container { return &Container{bindings: map[string]func() any{}} }
func (c *Container) Bind(k string, fn func() any) { c.bindings[k] = fn }
func (c *Container) Make(k string) any {
	if fn, ok := c.bindings[k]; ok {
		return fn()
	}
	return nil
}

func GenerateOpenAPI(rt *Router, title string) string {
	paths := map[string]map[string]any{}
	for _, entry := range rt.Routes() {
		if paths[entry.pattern] == nil {
			paths[entry.pattern] = map[string]any{}
		}
		paths[entry.pattern][strings.ToLower(entry.method)] = map[string]any{"summary": entry.method + " " + entry.pattern}
	}
	b, _ := json.Marshal(map[string]any{"openapi": "3.0.3", "info": map[string]string{"title": title}, "paths": paths})
	return string(b)
}
