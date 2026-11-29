package main

// First-run login choice for the web UI. The first visitor picks one of three
// modes; the choice is kept in auth.json inside the private state directory.
// To choose again, put a file named maos-reset-login on Box A's boot partition.

import (
 "crypto/rand"
 "crypto/subtle"
 _ "embed"
 "encoding/hex"
 "encoding/json"
 "errors"
 "net"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "time"
)

//go:embed login.html
var loginPage []byte

const (
 modeStrong = "strong" // machine-generated password, saved by the browser
 modePIN    = "pin"    // fixed PIN 0000
 modeOpen   = "none"   // no login
 simplePIN  = "0000"
 cookieName = "maos_session"
)

type Login struct{ Mode, Password, Session string }

func (l Login) valid() bool {
 switch l.Mode {
 case modeOpen:
  return true
 case modePIN:
  return l.Password == simplePIN && len(l.Session) == 64
 case modeStrong:
  return len(l.Password) >= 19 && len(l.Session) == 64
 }
 return false
}

// loadLogin returns the zero Login when no choice has been made yet. A damaged
// file is an error: falling back to first-run would let anyone take over.
func loadLogin(dir string) (Login, error) {
 var l Login
 b, e := os.ReadFile(filepath.Join(dir, "auth.json"))
 if errors.Is(e, os.ErrNotExist) {
  return l, nil
 }
 if e != nil {
  return l, e
 }
 if json.Unmarshal(b, &l) != nil || !l.valid() {
  return Login{}, errors.New("auth.json is damaged; reset it with maos-reset-login on the boot partition")
 }
 return l, nil
}

func saveLogin(dir string, l Login) error {
 b, e := json.Marshal(l)
 if e != nil {
  return e
 }
 f, e := os.CreateTemp(dir, "auth-*.tmp")
 if e != nil {
  return e
 }
 defer os.Remove(f.Name())
 _, e = f.Write(b)
 if e == nil {
  e = f.Sync()
 }
 if c := f.Close(); e == nil {
  e = c
 }
 if e != nil {
  return e
 }
 return os.Rename(f.Name(), filepath.Join(dir, "auth.json"))
}

// newPassword returns xxxx-xxxx-xxxx-xxxx without look-alike characters
// (31 symbols, 16 positions: about 79 bits).
func newPassword() (string, error) {
 const set = "abcdefghjkmnpqrstuvwxyz23456789"
 out := []byte{}
 b := make([]byte, 1)
 for n := 0; n < 16; {
  if _, e := rand.Read(b); e != nil {
   return "", e
  }
  if int(b[0]) >= 256-256%len(set) {
   continue
  }
  if n > 0 && n%4 == 0 {
   out = append(out, '-')
  }
  out = append(out, set[int(b[0])%len(set)])
  n++
 }
 return string(out), nil
}

func newLogin(mode string) (Login, error) {
 l := Login{Mode: mode}
 switch mode {
 case modeOpen:
  return l, nil
 case modePIN:
  l.Password = simplePIN
 case modeStrong:
  p, e := newPassword()
  if e != nil {
   return l, e
  }
  l.Password = p
 default:
  return l, errors.New("unknown login mode")
 }
 x := make([]byte, 32)
 if _, e := rand.Read(x); e != nil {
  return l, e
 }
 l.Session = hex.EncodeToString(x)
 return l, nil
}

// hostAllowed rejects public DNS names, which blocks DNS rebinding from web
// pages. This matters most when the owner chooses no login.
func hostAllowed(hostport string) bool {
 h, _, e := net.SplitHostPort(hostport)
 if e != nil {
  h = strings.Trim(hostport, "[]")
 }
 h = strings.ToLower(strings.TrimSuffix(h, "."))
 if net.ParseIP(h) != nil {
  return true
 }
 if h == "" {
  return false
 }
 if !strings.Contains(h, ".") {
  return true
 }
 for _, s := range []string{".local", ".lan", ".home", ".home.arpa", ".localdomain"} {
  if strings.HasSuffix(h, s) {
   return true
  }
 }
 return false
}

func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func setSession(w http.ResponseWriter, l Login) {
 http.SetCookie(w, &http.Cookie{Name: cookieName, Value: l.Session, Path: "/", MaxAge: 365 * 24 * 3600, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

func (a *App) currentLogin() Login {
 a.loginMu.Lock()
 defer a.loginMu.Unlock()
 return a.login
}

func showLogin(w http.ResponseWriter, status int) {
 w.Header().Set("Content-Type", "text/html; charset=utf-8")
 w.WriteHeader(status)
 w.Write(loginPage)
}

// setup stores the first choice. Later calls are refused.
func (a *App) setup(w http.ResponseWriter, r *http.Request) {
 if r.Method != "POST" || r.Header.Get("X-MAOS") != "1" {
  fail(w, 403, "Invalid request")
  return
 }
 var req struct{ Mode string }
 if !decode(w, r, &req) {
  return
 }
 a.loginMu.Lock()
 defer a.loginMu.Unlock()
 if a.login.Mode != "" {
  fail(w, 409, "Login already chosen")
  return
 }
 l, e := newLogin(req.Mode)
 if e != nil {
  fail(w, 400, e.Error())
  return
 }
 if e := saveLogin(a.dir, l); e != nil {
  fail(w, 500, "Could not save the choice")
  return
 }
 a.login = l
 if l.Mode != modeOpen {
  setSession(w, l)
 }
 reply(w, map[string]string{"Mode": l.Mode, "User": "maos", "Password": l.Password})
}

// signIn handles the native form, so browsers offer to save the password.
func (a *App) signIn(w http.ResponseWriter, r *http.Request, l Login) {
 if o := r.Header.Get("Origin"); o != "" {
  if u, e := url.Parse(o); e != nil || u.Host != r.Host {
   http.Error(w, "Invalid request", 403)
   return
  }
 }
 r.Body = http.MaxBytesReader(w, r.Body, 4096)
 if r.ParseForm() != nil || r.PostForm.Get("username") != "maos" || !same(r.PostForm.Get("password"), l.Password) {
  time.Sleep(500 * time.Millisecond)
  http.Redirect(w, r, "/login?error=1", http.StatusSeeOther)
  return
 }
 setSession(w, l)
 http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) auth(h http.Handler) http.Handler {
 return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  w.Header().Set("Cache-Control", "no-store")
  w.Header().Set("X-Content-Type-Options", "nosniff")
  w.Header().Set("X-Frame-Options", "DENY")
  w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
  if !hostAllowed(r.Host) {
   http.Error(w, "Open this page by IP address or local name", 403)
   return
  }
  if r.URL.Path == "/api/setup" {
   a.setup(w, r)
   return
  }
  l := a.currentLogin()
  page := r.Method == "GET" && (r.URL.Path == "/" || r.URL.Path == "/login")
  if l.Mode == "" {
   if page {
    showLogin(w, 200)
   } else {
    fail(w, 403, "Choose a login option first")
   }
   return
  }
  if r.URL.Path == "/login" {
   switch {
   case l.Mode == modeOpen:
    http.Redirect(w, r, "/", http.StatusSeeOther)
   case r.Method == "GET":
    showLogin(w, 200)
   case r.Method == "POST":
    a.signIn(w, r, l)
   default:
    http.Error(w, "Invalid request", 403)
   }
   return
  }
  if l.Mode != modeOpen {
   c, e := r.Cookie(cookieName)
   ok := e == nil && same(c.Value, l.Session)
   if u, p, basic := r.BasicAuth(); !ok && basic {
    ok = u == "maos" && same(p, l.Password)
   }
   if !ok {
    if page {
     http.Redirect(w, r, "/login", http.StatusSeeOther)
    } else {
     fail(w, 401, "Login required")
    }
    return
   }
  }
  if r.Method != "GET" && r.Method != "HEAD" && (r.Method != "POST" || r.Header.Get("X-MAOS") != "1") {
   http.Error(w, "Invalid request", 403)
   return
  }
  h.ServeHTTP(w, r)
 })
}
