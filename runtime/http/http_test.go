package http_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	meowhttp "github.com/135yshr/meow/runtime/http"
	"github.com/135yshr/meow/runtime/meowrt"
)

func newTestServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Write([]byte("pounce ok"))
	})
	mux.HandleFunc("/post", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		ct := r.Header.Get("Content-Type")
		w.Write([]byte("toss:" + ct + ":" + string(body)))
	})
	mux.HandleFunc("/put", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		ct := r.Header.Get("Content-Type")
		w.Write([]byte("knead:" + ct + ":" + string(body)))
	})
	mux.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Write([]byte("swat ok"))
	})
	mux.HandleFunc("/options", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "OPTIONS" {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Allow", "GET, POST, OPTIONS")
		w.Write([]byte("prowl ok"))
	})
	mux.HandleFunc("/large", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strings.Repeat("x", 2048)))
	})
	mux.HandleFunc("/echo-header", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		custom := r.Header.Get("X-Custom")
		w.Write([]byte("auth=" + auth + ",custom=" + custom))
	})
	mux.HandleFunc("/echo-ua", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.Header.Get("User-Agent")))
	})
	return httptest.NewServer(mux)
}

func TestPounce(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	result := flat(meowhttp.Pounce(meowrt.NewString(srv.URL + "/get")))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	if s.Val != "pounce ok" {
		t.Errorf("expected %q, got %q", "pounce ok", s.Val)
	}
}

func TestPounceConnectionRefused(t *testing.T) {
	srv := newTestServer()
	url := srv.URL
	srv.Close() // ensure connection refused
	name, fields := failure(t, meowhttp.Pounce(meowrt.NewString(url+"/get")))
	if name != "Unreachable" || fields["url"].String() != url+"/get" || fields["message"].String() == "" {
		t.Fatalf("expected Unreachable(url, message), got %s %v", name, fields)
	}
}

func TestPounceNonString(t *testing.T) {
	expectDefect(t, func() { flat(meowhttp.Pounce(meowrt.NewInt(42))) })
}

func TestTossStringBody(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	result := flat(meowhttp.Toss(
		meowrt.NewString(srv.URL+"/post"),
		meowrt.NewString("hello"),
	))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := "toss::hello"
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestTossStringBodyWithHeaders(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	result := flat(meowhttp.Toss(
		meowrt.NewString(srv.URL+"/post"),
		meowrt.NewString(`{"name":"Nyantyu"}`),
		meowrt.NewMap(map[string]meowrt.Value{
			"headers": meowrt.NewMap(map[string]meowrt.Value{
				"Content-Type": meowrt.NewString("application/json"),
			}),
		}),
	))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := `toss:application/json:{"name":"Nyantyu"}`
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestTossWrongArgCount(t *testing.T) {
	expectDefect(t, func() { flat(meowhttp.Toss(meowrt.NewString("http://example.com"))) })
	expectDefect(t, func() { flat(meowhttp.Pounce()) })
	expectDefect(t, func() {
		flat(meowhttp.Toss(meowrt.NewString("http://example.com"), meowrt.NewInt(5)))
	})
}

func TestKnead(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	result := flat(meowhttp.Knead(
		meowrt.NewString(srv.URL+"/put"),
		meowrt.NewMap(map[string]meowrt.Value{
			"name": meowrt.NewString("Tyako"),
		}),
	))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := `knead:application/json:{"name":"Tyako"}`
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestSwat(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	result := flat(meowhttp.Swat(meowrt.NewString(srv.URL + "/delete")))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	if s.Val != "swat ok" {
		t.Errorf("expected %q, got %q", "swat ok", s.Val)
	}
}

func TestSwatNonString(t *testing.T) {
	expectDefect(t, func() { flat(meowhttp.Swat(meowrt.NewInt(42))) })
}

func TestProwl(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	result := flat(meowhttp.Prowl(meowrt.NewString(srv.URL + "/options")))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	if s.Val != "prowl ok" {
		t.Errorf("expected %q, got %q", "prowl ok", s.Val)
	}
}

func TestProwlNonString(t *testing.T) {
	expectDefect(t, func() { flat(meowhttp.Prowl(meowrt.NewInt(42))) })
}

func TestPounceWithOptions(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	opts := meowrt.NewMap(map[string]meowrt.Value{
		"maxBodyBytes": meowrt.NewInt(4096),
	})
	result := flat(meowhttp.Pounce(meowrt.NewString(srv.URL+"/get"), opts))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	if s.Val != "pounce ok" {
		t.Errorf("expected %q, got %q", "pounce ok", s.Val)
	}
}

func TestNonPositiveMaxBodyBytes(t *testing.T) {
	opts := meowrt.NewMap(map[string]meowrt.Value{
		"maxBodyBytes": meowrt.NewInt(0),
	})
	expectDefectContaining(t, "maxBodyBytes must be positive", func() {
		flat(meowhttp.Pounce(meowrt.NewString("http://localhost/get"), opts))
	})
}

func TestPounceExceedsMaxBodyBytes(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	opts := meowrt.NewMap(map[string]meowrt.Value{
		"maxBodyBytes": meowrt.NewInt(16),
	})
	// /large returns 2048 bytes, limit is 16
	name, fields := failure(t, meowhttp.Pounce(meowrt.NewString(srv.URL+"/large"), opts))
	if name != "TooLarge" || fields["limit"].String() != "16" {
		t.Errorf("expected TooLarge(16), got %s %v", name, fields)
	}
}

func TestTossWithOptions(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	opts := meowrt.NewMap(map[string]meowrt.Value{
		"maxBodyBytes": meowrt.NewInt(4096),
		"headers": meowrt.NewMap(map[string]meowrt.Value{
			"Content-Type": meowrt.NewString("application/json"),
		}),
	})
	result := flat(meowhttp.Toss(
		meowrt.NewString(srv.URL+"/post"),
		meowrt.NewString(`{"name":"Nyantyu"}`),
		opts,
	))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := `toss:application/json:{"name":"Nyantyu"}`
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestTossMapBody(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	m := meowrt.NewMap(map[string]meowrt.Value{
		"name": meowrt.NewString("Nyantyu"),
	})
	result := flat(meowhttp.Toss(meowrt.NewString(srv.URL+"/post"), m))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := `toss:application/json:{"name":"Nyantyu"}`
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestTossMapBodyWithContentTypeOverride(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	m := meowrt.NewMap(map[string]meowrt.Value{
		"name": meowrt.NewString("Nyantyu"),
	})
	result := flat(meowhttp.Toss(
		meowrt.NewString(srv.URL+"/post"),
		m,
		meowrt.NewMap(map[string]meowrt.Value{
			"headers": meowrt.NewMap(map[string]meowrt.Value{
				"Content-Type": meowrt.NewString("text/plain"),
			}),
		}),
	))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := `toss:text/plain:{"name":"Nyantyu"}`
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestTossMapBodyWithOptions(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	m := meowrt.NewMap(map[string]meowrt.Value{
		"name": meowrt.NewString("Nyantyu"),
	})
	opts := meowrt.NewMap(map[string]meowrt.Value{
		"maxBodyBytes": meowrt.NewInt(4096),
	})
	result := flat(meowhttp.Toss(meowrt.NewString(srv.URL+"/post"), m, opts))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := `toss:application/json:{"name":"Nyantyu"}`
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestKneadMapBody(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	m := meowrt.NewMap(map[string]meowrt.Value{
		"name": meowrt.NewString("Tyako"),
	})
	result := flat(meowhttp.Knead(meowrt.NewString(srv.URL+"/put"), m))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := `knead:application/json:{"name":"Tyako"}`
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestTossNestedMapBody(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	m := meowrt.NewMap(map[string]meowrt.Value{
		"cats": meowrt.NewList(
			meowrt.NewString("Nyantyu"),
			meowrt.NewString("Tyako"),
		),
		"count": meowrt.NewInt(2),
	})
	result := flat(meowhttp.Toss(meowrt.NewString(srv.URL+"/post"), m))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := `toss:application/json:{"cats":["Nyantyu","Tyako"],"count":2}`
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestSwatWithOptions(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	opts := meowrt.NewMap(map[string]meowrt.Value{
		"maxBodyBytes": meowrt.NewInt(4096),
	})
	result := flat(meowhttp.Swat(meowrt.NewString(srv.URL+"/delete"), opts))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	if s.Val != "swat ok" {
		t.Errorf("expected %q, got %q", "swat ok", s.Val)
	}
}

// --- Custom header tests ---

func TestPounceWithHeaders(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	opts := meowrt.NewMap(map[string]meowrt.Value{
		"headers": meowrt.NewMap(map[string]meowrt.Value{
			"Authorization": meowrt.NewString("Bearer token123"),
			"X-Custom":      meowrt.NewString("hello"),
		}),
	})
	result := flat(meowhttp.Pounce(meowrt.NewString(srv.URL+"/echo-header"), opts))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := "auth=Bearer token123,custom=hello"
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestSwatWithHeaders(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		w.Write([]byte("auth=" + auth))
	})
	headerSrv := httptest.NewServer(mux)
	defer headerSrv.Close()

	opts := meowrt.NewMap(map[string]meowrt.Value{
		"headers": meowrt.NewMap(map[string]meowrt.Value{
			"Authorization": meowrt.NewString("Bearer swat-token"),
		}),
	})
	result := flat(meowhttp.Swat(meowrt.NewString(headerSrv.URL+"/"), opts))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := "auth=Bearer swat-token"
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestProwlWithHeaders(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		w.Write([]byte("auth=" + auth))
	})
	headerSrv := httptest.NewServer(mux)
	defer headerSrv.Close()

	opts := meowrt.NewMap(map[string]meowrt.Value{
		"headers": meowrt.NewMap(map[string]meowrt.Value{
			"Authorization": meowrt.NewString("Bearer prowl-token"),
		}),
	})
	result := flat(meowhttp.Prowl(meowrt.NewString(headerSrv.URL+"/"), opts))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := "auth=Bearer prowl-token"
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestTossMapBodyWithHeaders(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		auth := r.Header.Get("Authorization")
		ct := r.Header.Get("Content-Type")
		w.Write([]byte("auth=" + auth + ",ct=" + ct + ",body=" + string(body)))
	})
	headerSrv := httptest.NewServer(mux)
	defer headerSrv.Close()

	m := meowrt.NewMap(map[string]meowrt.Value{
		"name": meowrt.NewString("Nyantyu"),
	})
	opts := meowrt.NewMap(map[string]meowrt.Value{
		"headers": meowrt.NewMap(map[string]meowrt.Value{
			"Authorization": meowrt.NewString("Bearer post-token"),
		}),
	})
	result := flat(meowhttp.Toss(meowrt.NewString(headerSrv.URL+"/"), m, opts))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := `auth=Bearer post-token,ct=application/json,body={"name":"Nyantyu"}`
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

func TestKneadStringBodyWithHeaders(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	result := flat(meowhttp.Knead(
		meowrt.NewString(srv.URL+"/put"),
		meowrt.NewString("raw data"),
		meowrt.NewMap(map[string]meowrt.Value{
			"headers": meowrt.NewMap(map[string]meowrt.Value{
				"Content-Type": meowrt.NewString("text/plain"),
			}),
		}),
	))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	expected := "knead:text/plain:raw data"
	if s.Val != expected {
		t.Errorf("expected %q, got %q", expected, s.Val)
	}
}

// --- User-Agent tests ---

func TestDefaultUserAgent(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	result := flat(meowhttp.Pounce(meowrt.NewString(srv.URL + "/echo-ua")))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	if s.Val != "meow-http-client/2.0" {
		t.Errorf("expected %q, got %q", "meow-http-client/2.0", s.Val)
	}
}

func TestUserAgentOverride(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	opts := meowrt.NewMap(map[string]meowrt.Value{
		"headers": meowrt.NewMap(map[string]meowrt.Value{
			"User-Agent": meowrt.NewString("custom-agent/1.0"),
		}),
	})
	result := flat(meowhttp.Pounce(meowrt.NewString(srv.URL+"/echo-ua"), opts))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	if s.Val != "custom-agent/1.0" {
		t.Errorf("expected %q, got %q", "custom-agent/1.0", s.Val)
	}
}

func TestTossDefaultUserAgent(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.Header.Get("User-Agent")))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	result := flat(meowhttp.Toss(
		meowrt.NewString(srv.URL+"/"),
		meowrt.NewString("body"),
	))
	s, ok := result.(*meowrt.String)
	if !ok {
		t.Fatalf("expected String, got %T", result)
	}
	if s.Val != "meow-http-client/2.0" {
		t.Errorf("expected %q, got %q", "meow-http-client/2.0", s.Val)
	}
}

func TestBadOptionsAreRefused(t *testing.T) {
	url := meowrt.NewString("http://localhost/get")
	cases := map[string]meowrt.Value{
		"maxBodyBytes must be an Int": meowrt.NewMap(map[string]meowrt.Value{"maxBodyBytes": meowrt.NewString("10")}),
		"headers must be a Map":       meowrt.NewMap(map[string]meowrt.Value{"headers": meowrt.NewString("x")}),
		"must be a String":            meowrt.NewMap(map[string]meowrt.Value{"headers": meowrt.NewMap(map[string]meowrt.Value{"X": meowrt.NewInt(5)})}),
		"unknown option":              meowrt.NewMap(map[string]meowrt.Value{"timeout": meowrt.NewInt(1)}),
		"options must be a Map":       meowrt.NewInt(3),
	}
	for want, opts := range cases {
		expectDefectContaining(t, want, func() { flat(meowhttp.Pounce(url, opts)) })
	}
}

// expectDefectContaining is expectDefect, and the report names what was wrong.
func expectDefectContaining(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		v, ok := meowrt.AsViolation(r)
		if !ok || v.Kind != meowrt.KindDefect || !strings.Contains(v.Msg(), want) {
			t.Errorf("recovered %#v, want a defect containing %q", r, want)
		}
	}()
	fn()
	t.Errorf("did not end in a defect containing %q", want)
}

// expectDefect fails the test unless fn ends in a defect: a call made wrongly
// is the program's mistake, which nothing can catch.
func expectDefect(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if v, ok := meowrt.AsViolation(r); !ok || v.Kind != meowrt.KindDefect {
			t.Fatalf("recovered %#v, want a defect", r)
		}
	}()
	fn()
	t.Fatal("did not end in a defect")
}

// failure is the HttpError an Err holds: the name of its variant and its fields.
func failure(t *testing.T, v meowrt.Value) (string, map[string]meowrt.Value) {
	t.Helper()
	if !meowrt.IsErr(v) {
		t.Fatalf("expected an Err, got %s", v)
	}
	k, ok := meowrt.TryError(v).(*meowrt.Kitty)
	if !ok || k.Sum != "HttpError" {
		t.Fatalf("expected an HttpError, got %s", meowrt.TryError(v))
	}
	return k.TypeName, k.Fields
}

// flat is what a call came back with: the value inside an Ok, or the error
// inside an Err, so that a test reads either as it is.
func flat(v meowrt.Value) meowrt.Value {
	if meowrt.IsErr(v) {
		return meowrt.TryError(v)
	}
	if k, ok := v.(*meowrt.Kitty); ok && k.Sum == meowrt.SumResult && k.TypeName == meowrt.VariantOk {
		return meowrt.TryValue(v)
	}
	return v
}
