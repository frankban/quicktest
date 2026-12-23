package quicktest_test

import (
	"strings"
	"testing"

	qt "github.com/frankban/quicktest"
)

func withTmpdirElide(name string, f func(dir string)) {
	f("/tmp/x")
}

func TestClosureStackElidesFunctionBody(t *testing.T) {
	tt := &testingT{}
	c := qt.New(tt)
	withTmpdirElide("test-", func(dir string) {
		c.Assert(42, qt.Equals, 47)
	})
	s := tt.fatalString()
	if strings.Contains(s, "c.Assert(42, qt.Equals, 47)\n        })") {
		t.Errorf("stack trace includes entire closure body:\n%s", s)
	}
	if !strings.Contains(s, `withTmpdirElide("test-", func(dir string) { ... })`) {
		t.Errorf("stack trace does not elide closure body:\n%s", s)
	}
}

func withNameElide(f func(), name string) {
	f()
}

func TestClosureStackKeepsRemainingArguments(t *testing.T) {
	tt := &testingT{}
	c := qt.New(tt)
	withNameElide(func() {
		// This comment is part of the body.
		c.Assert(42, qt.Equals, 47)
	}, "the name")
	s := tt.fatalString()
	if !strings.Contains(s, "    withNameElide(func() { ... }, \"the name\")\n") {
		t.Errorf("unexpected stack trace:\n%s", s)
	}
	if !strings.Contains(s, "    c.Assert(42, qt.Equals, 47)\n") {
		t.Errorf("stack trace does not include the assertion:\n%s", s)
	}
}

func TestStringWithFuncIsNotElided(t *testing.T) {
	tt := &testingT{}
	c := qt.New(tt)
	c.Assert([]string{
		"call func(x) here",
		"b",
	}, qt.HasLen, 3)
	s := tt.fatalString()
	if !strings.Contains(s, "}, qt.HasLen, 3)") {
		t.Errorf("unexpected stack trace:\n%s", s)
	}
}
