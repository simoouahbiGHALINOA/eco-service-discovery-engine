package registry

import (
	"testing"
	"time"
)

func TestRegisterResolveAndExpire(t *testing.T) {
	registry := New()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := registry.Register("catalog", "10.0.0.2:8080", time.Minute, now); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("catalog", "10.0.0.1:8080", time.Minute, now); err != nil {
		t.Fatal(err)
	}
	got := registry.Resolve("catalog", now)
	if len(got) != 2 || got[0].Address != "10.0.0.1:8080" {
		t.Fatalf("unexpected endpoints: %#v", got)
	}
	if expired := registry.Resolve("catalog", now.Add(time.Minute)); len(expired) != 0 {
		t.Fatalf("expired endpoints remain: %#v", expired)
	}
}

func TestRegisterRejectsInvalidInput(t *testing.T) {
	if err := New().Register("", "127.0.0.1:80", time.Minute, time.Now()); err == nil {
		t.Fatal("Register() accepted an empty service")
	}
}
