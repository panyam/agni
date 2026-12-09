package service

import (
	"bytes"
	"testing"
)

func TestDerivedKeysMatchUnderOneKeyAndDifferByLabel(t *testing.T) {
	a, b := NewDesignKeys([]byte("shared")), NewDesignKeys([]byte("shared"))
	if !bytes.Equal(a.Derive("part tokens"), b.Derive("part tokens")) {
		t.Error("two DesignKeys under one key derive different part-token keys")
	}
	if bytes.Equal(a.Derive("part tokens"), a.Derive("other")) {
		t.Error("two labels derive the same key")
	}
	if bytes.Equal(NewDesignKeys(nil).Derive("part tokens"), NewDesignKeys(nil).Derive("part tokens")) {
		t.Error("two drawn keys derive the same key")
	}
}
