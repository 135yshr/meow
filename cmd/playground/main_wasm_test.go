//go:build js && wasm

package main

import (
	"encoding/json"
	"strings"
	"syscall/js"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
)

// play runs source the way the page does and reads the JSON it answers.
func play(t *testing.T, d *dialect.Dialect, source string) result {
	t.Helper()
	answer, ok := runIn(d, []js.Value{js.ValueOf(source)}).(string)
	if !ok {
		t.Fatal("runIn did not answer a string")
	}
	var r result
	if err := json.Unmarshal([]byte(answer), &r); err != nil {
		t.Fatalf("cannot read %q: %v", answer, err)
	}
	return r
}

// A program that calls a Go package the playground carries runs, in the build
// that is shipped.
func TestPlaygroundCallsGo(t *testing.T) {
	r := play(t, dialect.Meow, "nab go \"strings\"\nnya(strings.to_upper(\"nyan\"))\n")
	if r.Error != "" || r.Output != "NYAN\n" {
		t.Errorf("output %q, error %q", r.Output, r.Error)
	}
}

// A package it does not carry is refused before anything runs, with the list
// of those it does and how to run the program with the command line.
func TestPlaygroundRefusesOtherGoPackages(t *testing.T) {
	r := play(t, dialect.Meow, "nya(\"before\")\nnab go \"net/http\"\n")
	if r.Output != "" {
		t.Errorf("printed %q before refusing", r.Output)
	}
	for _, want := range []string{
		`nab go "net/http"`, "not supported in the playground",
		"encoding/json, math, regexp, strconv, strings, time, unicode, unicode/utf8",
		"meow run file.nyan",
	} {
		if !strings.Contains(r.Error, want) {
			t.Errorf("error %q lacks %q", r.Error, want)
		}
	}
}
