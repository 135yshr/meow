package http

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/135yshr/meow/runtime/meowrt"
)

const defaultMaxBodyBytes int64 = 1 << 20 // 1 MiB
const userAgent = "meow-http-client/2.0"

var client = &http.Client{
	Timeout: 10 * time.Second,
}

type options struct {
	maxBodyBytes int64
	headers      map[string]string
}

func parseOptions(args []meowrt.Value, requiredArgs int) ([]meowrt.Value, options, error) {
	opts := options{maxBodyBytes: defaultMaxBodyBytes}
	if len(args) > requiredArgs {
		if m, ok := args[len(args)-1].(*meowrt.Map); ok {
			o, err := extractOptions(m)
			if err != nil {
				return nil, opts, err
			}
			return args[:len(args)-1], o, nil
		}
		return nil, opts, fmt.Errorf("options must be a Map, got %s", args[len(args)-1].Type())
	}
	return args, opts, nil
}

// expectString extracts a Go string from a meowrt.Value, returning an error on
// type mismatch instead of panicking.
func expectString(funcName string, v meowrt.Value) (string, error) {
	// What is not a string is the program's mistake, not something the network
	// did: it is a defect, which nothing catches.
	if v == nil {
		meowrt.Defect("Hiss! %s expects a String, got nothing, nya~", funcName)
	}
	if f, ok := v.(*meowrt.Furball); ok {
		meowrt.Defect("Hiss! %s was given a failure (it said: %s); handle it with ? or ~> first, nya~", funcName, f.Msg())
	}
	s, ok := v.(*meowrt.String)
	if !ok {
		meowrt.Defect("Hiss! %s expects a String, got %s, nya~", funcName, v.Type())
	}
	return s.Val, nil
}

// readBody reads the response body, up to limit bytes.
func readBody(resp *http.Response, limit int64) (string, error) {
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return "", err
	}
	if int64(len(body)) > limit {
		return "", fmt.Errorf("response body exceeds %d bytes", limit)
	}
	return string(body), nil
}

// bodyOrFurball is the result used by the verb functions, which yield the
// response body directly.
//
// A 4xx or 5xx response is a failed request, so it produces a Furball naming
// the status. Previously the error body was returned as an ordinary String,
// which made a 401 indistinguishable from success without matching on the text
// of the body — so failures passed silently through code that never asked.
func bodyOrFurball(funcName string, resp *http.Response, limit int64) meowrt.Value {
	body, err := readBody(resp, limit)
	if err != nil {
		return furball(err)
	}
	if resp.StatusCode >= 400 {
		// The status alone rarely explains the failure, and the body is no
		// longer returned for these responses, so carry an excerpt of it.
		return &meowrt.Furball{Message: fmt.Sprintf(
			"Hiss! %s got HTTP %d %s%s, nya~",
			funcName, resp.StatusCode, http.StatusText(resp.StatusCode), bodyExcerpt(body))}
	}
	return meowrt.NewString(body)
}

// maxExcerptBytes bounds how much of an error body is quoted in a Furball, so
// that a large error page cannot swamp the message.
const maxExcerptBytes = 200

// bodyExcerpt renders a short, single-line quote of an error body, or "" when
// there is nothing useful to show.
func bodyExcerpt(body string) string {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return ""
	}
	truncated := false
	if len(trimmed) > maxExcerptBytes {
		// Cut on a rune boundary so the excerpt stays valid UTF-8.
		trimmed = strings.ToValidUTF8(trimmed[:maxExcerptBytes], "")
		truncated = true
	}
	trimmed = strings.Join(strings.Fields(trimmed), " ")
	if truncated {
		trimmed += "..."
	}
	return ": " + trimmed
}

// fullResponse builds the Map returned by chase, describing the whole response
// rather than just its body.
func fullResponse(resp *http.Response, limit int64) meowrt.Value {
	body, err := readBody(resp, limit)
	if err != nil {
		return furball(err)
	}
	// Join repeated values rather than taking the first: chase exists to report
	// the whole response, and headers such as Set-Cookie legitimately repeat.
	headers := make(map[string]meowrt.Value, len(resp.Header))
	for k, values := range resp.Header {
		headers[k] = meowrt.NewString(strings.Join(values, ", "))
	}
	return meowrt.NewMap(map[string]meowrt.Value{
		"status":  meowrt.NewInt(int64(resp.StatusCode)),
		"ok":      meowrt.NewBool(resp.StatusCode >= 200 && resp.StatusCode < 300),
		"body":    meowrt.NewString(body),
		"headers": meowrt.NewMap(headers),
	})
}

// extractOptions reads option fields from a Map value. An option of the wrong
// type, or one that is not known, is an error rather than silently ignored: a
// dropped maxBodyBytes or header changes what the request does.
func extractOptions(m *meowrt.Map) (options, error) {
	opts := options{maxBodyBytes: defaultMaxBodyBytes}
	for k := range m.Items {
		if k != "maxBodyBytes" && k != "headers" {
			return opts, fmt.Errorf("unknown option %q (known: maxBodyBytes, headers)", k)
		}
	}
	if v, found := m.Get("maxBodyBytes"); found {
		n, ok := v.(*meowrt.Int)
		if !ok {
			return opts, fmt.Errorf("maxBodyBytes must be an Int, got %s", v.Type())
		}
		if n.Val <= 0 {
			return opts, fmt.Errorf("maxBodyBytes must be positive, got %d", n.Val)
		}
		opts.maxBodyBytes = n.Val
	}
	if v, found := m.Get("headers"); found {
		hm, ok := v.(*meowrt.Map)
		if !ok {
			return opts, fmt.Errorf("headers must be a Map, got %s", v.Type())
		}
		opts.headers = make(map[string]string, len(hm.Items))
		for k, val := range hm.Items {
			s, ok := val.(*meowrt.String)
			if !ok {
				return opts, fmt.Errorf("header %q must be a String, got %s", k, val.Type())
			}
			opts.headers[k] = s.Val
		}
	}
	return opts, nil
}

// newRequest creates an http.Request with the default User-Agent set.
func newRequest(method, url string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	return req, nil
}

// applyHeaders sets custom headers from options on the request.
func applyHeaders(req *http.Request, opts options) {
	for k, v := range opts.headers {
		req.Header.Set(k, v)
	}
}

// misuse ends the program at a call made wrongly: a wrong number of arguments,
// or an argument of the wrong kind. That is the program's own mistake, not
// something the network did, so it is a defect that nothing catches, where a
// refused connection or a bad status stays a failure to handle.
func misuse(err error) meowrt.Value {
	return meowrt.Defect("Hiss! %s, nya~", err.Error())
}

// furball wraps an error as a Meow Furball value with the "Hiss! ... nya~" form.
func furball(err error) meowrt.Value {
	return &meowrt.Furball{Message: "Hiss! " + err.Error() + ", nya~"}
}

// firstFurball returns the first Furball value among args, or nil.
func firstFurball(args []meowrt.Value) meowrt.Value {
	for _, a := range args {
		if f, ok := a.(*meowrt.Furball); ok {
			meowrt.Defect("Hiss! a request was given a failure (it said: %s); handle it with ? or ~> first, nya~", f.Msg())
		}
	}
	return nil
}

// doWithBody performs an HTTP request with a body (POST/PUT).
// Supported argument patterns:
//
//	(url, mapBody)       → JSON body, Content-Type: application/json
//	(url, strBody)       → string body, no Content-Type
//	(url, mapBody, opts) → JSON body, ct=application/json, headers can override
//	(url, strBody, opts) → string body, Content-Type via headers
func doWithBody(funcName, method string, args []meowrt.Value) meowrt.Value {
	if f := firstFurball(args); f != nil {
		return f
	}
	if len(args) < 2 || len(args) > 3 {
		return misuse(fmt.Errorf("%s expects 2-3 arguments, got %d", funcName, len(args)))
	}

	u, err := expectString(funcName, args[0])
	if err != nil {
		return misuse(err)
	}

	var body string
	var ct string
	opts := options{maxBodyBytes: defaultMaxBodyBytes}

	switch b := args[1].(type) {
	case *meowrt.Map:
		body = meowrt.ToJSON(b)
		ct = "application/json"
	case *meowrt.String:
		body = b.Val
	default:
		return misuse(fmt.Errorf("%s: body must be String or Map, got %s", funcName, args[1].Type()))
	}

	if len(args) == 3 {
		optsMap, ok := args[2].(*meowrt.Map)
		if !ok {
			return misuse(fmt.Errorf("%s: 3rd argument must be Map, got %s", funcName, args[2].Type()))
		}
		o, oerr := extractOptions(optsMap)
		if oerr != nil {
			return misuse(oerr)
		}
		opts = o
	}

	req, err := newRequest(method, u, strings.NewReader(body))
	if err != nil {
		return furball(err)
	}
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	applyHeaders(req, opts)

	resp, err := client.Do(req)
	if err != nil {
		return furball(err)
	}
	defer resp.Body.Close()
	return bodyOrFurball(funcName, resp, opts.maxBodyBytes)
}

// doSimple handles the common GET/DELETE/OPTIONS pattern: single URL argument
// plus optional headers/options map.
func doSimple(funcName, method string, args []meowrt.Value) meowrt.Value {
	if f := firstFurball(args); f != nil {
		return f
	}
	posArgs, opts, err := parseOptions(args, 1)
	if err != nil {
		return misuse(err)
	}
	if len(posArgs) != 1 {
		return misuse(fmt.Errorf("%s expects 1 argument (url), got %d", funcName, len(posArgs)))
	}
	u, err := expectString(funcName, posArgs[0])
	if err != nil {
		return misuse(err)
	}
	req, err := newRequest(method, u, nil)
	if err != nil {
		return furball(err)
	}
	applyHeaders(req, opts)
	resp, err := client.Do(req)
	if err != nil {
		return furball(err)
	}
	defer resp.Body.Close()
	return bodyOrFurball(funcName, resp, opts.maxBodyBytes)
}

// Pounce performs an HTTP GET request and returns the response body as a String.
func Pounce(args ...meowrt.Value) meowrt.Value {
	return doSimple("pounce", "GET", args)
}

// Toss performs an HTTP POST request.
func Toss(args ...meowrt.Value) meowrt.Value {
	return doWithBody("toss", "POST", args)
}

// Knead performs an HTTP PUT request.
func Knead(args ...meowrt.Value) meowrt.Value {
	return doWithBody("knead", "PUT", args)
}

// Swat performs an HTTP DELETE request and returns the response body as a String.
func Swat(args ...meowrt.Value) meowrt.Value {
	return doSimple("swat", "DELETE", args)
}

// Prowl performs an HTTP OPTIONS request and returns the response body as a String.
func Prowl(args ...meowrt.Value) meowrt.Value {
	return doSimple("prowl", "OPTIONS", args)
}

// Chase performs a request with any method and returns the whole response as a
// Map, rather than just its body:
//
//	{"status": 200, "ok": yarn, "body": "...", "headers": {...}}
//
// It is the way to inspect a status code. The verb functions above answer
// "give me the body, and fail if it did not work"; chase answers "tell me what
// happened", which is what a reachability or health check actually needs.
//
// Arguments are (method, url), optionally followed by a body and then an
// options Map. The body is positional rather than trailing so that it cannot be
// confused with the options Map; pass catnap to send no body:
//
//	http.chase("GET", url)
//	http.chase("GET", url, catnap, {"headers": {...}})
//	http.chase("POST", url, {"name": "Nyantyu"})
//	http.chase("POST", url, "raw body", {"headers": {...}})
func Chase(args ...meowrt.Value) meowrt.Value {
	if f := firstFurball(args); f != nil {
		return f
	}
	if len(args) < 2 || len(args) > 4 {
		return misuse(fmt.Errorf("chase expects 2-4 arguments (method, url [, body [, options]]), got %d", len(args)))
	}

	method, err := expectString("chase", args[0])
	if err != nil {
		return misuse(err)
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		return misuse(errors.New("chase expects a non-empty method"))
	}
	u, err := expectString("chase", args[1])
	if err != nil {
		return misuse(err)
	}

	var body io.Reader
	var ct string
	if len(args) >= 3 {
		switch b := args[2].(type) {
		case nil, *meowrt.NilValue:
			// no body
		case *meowrt.Map:
			body = strings.NewReader(meowrt.ToJSON(b))
			ct = "application/json"
		case *meowrt.String:
			body = strings.NewReader(b.Val)
		default:
			return misuse(fmt.Errorf("chase: body must be String, Map or catnap, got %s", b.Type()))
		}
	}

	opts := options{maxBodyBytes: defaultMaxBodyBytes}
	if len(args) == 4 {
		optsMap, ok := args[3].(*meowrt.Map)
		if !ok {
			return misuse(fmt.Errorf("chase: 4th argument must be Map, got %s", args[3].Type()))
		}
		o, oerr := extractOptions(optsMap)
		if oerr != nil {
			return misuse(oerr)
		}
		opts = o
	}

	req, err := newRequest(method, u, body)
	if err != nil {
		return furball(err)
	}
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	applyHeaders(req, opts)

	resp, err := client.Do(req)
	if err != nil {
		return furball(err)
	}
	defer resp.Body.Close()
	return fullResponse(resp, opts.maxBodyBytes)
}
