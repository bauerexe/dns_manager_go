package dns

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManagerAddListDelete(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "resolv.conf")
	m := NewManager(path)

	if err := m.Add("8.8.8.8"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := m.Add("1.1.1.1"); err != nil {
		t.Fatalf("add: %v", err)
	}
	servers, err := m.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("want 2 servers, got %d", len(servers))
	}
	if err := m.Delete("8.8.8.8"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	servers, err = m.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(servers) != 1 || servers[0] != "1.1.1.1" {
		t.Fatalf("unexpected servers: %#v", servers)
	}
}

func TestManagerErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "resolv.conf")
	m := NewManager(path)

	cases := []struct {
		name string
		err  error
		fn   func() error
	}{
		{"bad ip add", ErrInvalidIP, func() error { return m.Add("bad") }},
		{"delete missing", ErrNotFound, func() error { return m.Delete("8.8.8.8") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); err != tc.err {
				t.Fatalf("want %v got %v", tc.err, err)
			}
		})
	}

	if err := os.WriteFile(path, []byte("nameserver 8.8.8.8\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.Add("8.8.8.8"); err != ErrAlreadyExists {
		t.Fatalf("want ErrAlreadyExists got %v", err)
	}
}
