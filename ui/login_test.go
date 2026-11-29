package main

import (
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "testing"
)

func testLogin() Login {
 return Login{Mode: modeStrong, Password: "abcd-efgh-jkmn-pqrs", Session: strings.Repeat("a", 64)}
}

func call(a *App, method, path, body string, edit func(*http.Request)) *httptest.ResponseRecorder {
 r := httptest.NewRequest(method, path, strings.NewReader(body))
 r.Host = "10.0.0.1:8080"
 if edit != nil {
  edit(r)
 }
 w := httptest.NewRecorder()
 a.auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })).ServeHTTP(w, r)
 return w
}
func maos(r *http.Request) { r.Header.Set("X-MAOS", "1") }

func TestFirstRunChoices(t *testing.T) {
 for _, mode := range []string{modeStrong, modePIN, modeOpen} {
  a := &App{dir: t.TempDir()}
  if w := call(a, "GET", "/", "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), `data-mode="strong"`) {
   t.Fatal(mode, "setup page", w.Code)
  }
  if w := call(a, "GET", "/api/status", "", nil); w.Code != 403 {
   t.Fatal(mode, "API open before setup", w.Code)
  }
  body := `{"Mode":"` + mode + `"}`
  if w := call(a, "POST", "/api/setup", body, nil); w.Code != 403 {
   t.Fatal(mode, "setup without header", w.Code)
  }
  w := call(a, "POST", "/api/setup", body, maos)
  if w.Code != 200 {
   t.Fatal(mode, w.Code, w.Body.String())
  }
  if call(a, "POST", "/api/setup", `{"Mode":"none"}`, maos).Code != 409 {
   t.Fatal(mode, "choice could be replaced")
  }
  saved, e := loadLogin(a.dir)
  if e != nil || saved != a.login {
   t.Fatal(mode, "not persisted", e)
  }
  if s, _ := os.Stat(filepath.Join(a.dir, "auth.json")); s.Mode().Perm() != 0600 {
   t.Fatal("auth.json mode", s.Mode())
  }
  switch mode {
  case modeOpen:
   if len(w.Result().Cookies()) != 0 || call(a, "GET", "/api/status", "", nil).Code != 204 {
    t.Fatal("open mode")
   }
   if call(a, "POST", "/api/clear", "", nil).Code != 403 {
    t.Fatal("open mode accepted a write without header")
   }
   continue
  case modePIN:
   if a.login.Password != "0000" {
    t.Fatal("pin")
   }
  case modeStrong:
   if !regexp.MustCompile(`^([a-hj-km-np-z2-9]{4}-){3}[a-hj-km-np-z2-9]{4}$`).MatchString(a.login.Password) {
    t.Fatal("password format", a.login.Password)
   }
  }
  c := w.Result().Cookies()
  if len(c) != 1 || !c[0].HttpOnly || c[0].SameSite != http.SameSiteStrictMode {
   t.Fatal(mode, "cookie", c)
  }
  if call(a, "GET", "/api/status", "", func(r *http.Request) { r.AddCookie(c[0]) }).Code != 204 {
   t.Fatal(mode, "cookie rejected")
  }
  if call(a, "GET", "/api/status", "", nil).Code != 401 {
   t.Fatal(mode, "anonymous access")
  }
  if w := call(a, "GET", "/", "", nil); w.Code != 303 || w.Header().Get("Location") != "/login" {
   t.Fatal(mode, "redirect", w.Code)
  }
  form := func(pass, origin string) *httptest.ResponseRecorder {
   return call(a, "POST", "/login", url.Values{"username": {"maos"}, "password": {pass}}.Encode(), func(r *http.Request) {
    r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    if origin != "" {
     r.Header.Set("Origin", origin)
    }
   })
  }
  if w := form(a.login.Password, "http://10.0.0.1:8080"); w.Code != 303 || w.Header().Get("Location") != "/" || len(w.Result().Cookies()) != 1 {
   t.Fatal(mode, "sign in", w.Code)
  }
  if w := form("wrong", ""); len(w.Result().Cookies()) != 0 || w.Header().Get("Location") != "/login?error=1" {
   t.Fatal(mode, "wrong password")
  }
  if form(a.login.Password, "http://evil.example").Code != 403 {
   t.Fatal(mode, "cross-origin sign in")
  }
 }
}

func TestHostCheckAndDamagedFile(t *testing.T) {
 for h, want := range map[string]bool{"10.0.0.1:8080": true, "[fe80::1]:8080": true, "192.168.1.5": true, "maos-A-cm4:8080": true, "maos.local": true, "box.home.arpa:8080": true, "evil.example.com:8080": false, "10.0.0.1.evil.example": false, "": false} {
  if hostAllowed(h) != want {
   t.Fatal("host", h)
  }
 }
 a := &App{dir: t.TempDir(), login: Login{Mode: modeOpen}}
 if call(a, "GET", "/api/status", "", func(r *http.Request) { r.Host = "evil.example:8080" }).Code != 403 {
  t.Fatal("rebinding accepted")
 }
 dir := t.TempDir()
 for _, bad := range []string{"", "{", `{"Mode":"strong"}`, `{"Mode":"pin","Password":"1234"}`} {
  os.WriteFile(filepath.Join(dir, "auth.json"), []byte(bad), 0600)
  if _, e := loadLogin(dir); e == nil {
   t.Fatalf("damaged file accepted: %q", bad)
  }
 }
}
