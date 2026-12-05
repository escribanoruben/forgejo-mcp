package scoping

import (
	"os/exec"
	"testing"
)

func TestParseOriginURL(t *testing.T) {
	host := "forgejo.example.net"
	cases := []struct {
		raw  string
		want string
		ok   bool
	}{
		{"https://forgejo.example.net/ruben/mail-mcp", "ruben/mail-mcp", true},
		{"https://forgejo.example.net/ruben/mail-mcp.git", "ruben/mail-mcp", true},
		{"https://forgejo.example.net/ruben/mail-mcp.git/", "ruben/mail-mcp", true},
		{"https://FORGEJO.EXAMPLE.NET/ruben/mail-mcp.git", "ruben/mail-mcp", true},
		{"https://forgejo.example.net:8443/ruben/mail-mcp.git", "ruben/mail-mcp", true},
		{"ssh://git@forgejo.example.net:2222/ruben/mail-mcp.git", "ruben/mail-mcp", true},
		{"git@forgejo.example.net:ruben/mail-mcp.git", "ruben/mail-mcp", true},
		{"https://github.com/ruben/mail-mcp.git", "", false},
		{"https://forgejo.example.net/only-owner.git", "", false},
		{"no-es-una-url", "", false},
	}
	for _, tc := range cases {
		got, err := ParseOriginURL(tc.raw, host)
		if tc.ok {
			if err != nil {
				t.Errorf("%q: error inesperado: %v", tc.raw, err)
				continue
			}
			if got != tc.want {
				t.Errorf("%q: got %q, want %q", tc.raw, got, tc.want)
			}
		} else if err == nil {
			t.Errorf("%q: se esperaba error, got %q", tc.raw, got)
		}
	}
}

func TestScopeModes(t *testing.T) {
	// origin: sin repo detectable → error de construcción.
	if _, err := New(ModeOrigin, nil, "https://forgejo.example.net", "/tmp"); err == nil {
		t.Fatalf("modo origin con cwd sin repo: se esperaba fallo de construcción")
	}

	// fixed.
	s, err := New(ModeFixed, []string{"ruben/a", "ruben/b"}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Check("ruben", "a"); err != nil {
		t.Errorf("ruben/a debería estar permitido: %v", err)
	}
	if err := s.Check("otro", "c"); err == nil {
		t.Errorf("otro/c debería rechazarse")
	}

	// all.
	s, err = New(ModeAll, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Check("cualquiera", "repo"); err != nil {
		t.Errorf("modo all no debe restringir: %v", err)
	}
	if _, err := s.Default(); err == nil {
		t.Errorf("Default en modo all exige owner/repo explícitos")
	}

	// fixed con entrada inválida.
	if _, err := New(ModeFixed, []string{"sin-slash"}, "", ""); err == nil {
		t.Fatalf("allowed inválido debe fallar")
	}
}

// TestRepoFromOriginReal valida la detección contra un repo temporal con
// origin falso pero forma realista.
func TestRepoFromOriginReal(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git("init", "-q")
	git("remote", "add", "origin", "git@forgejo.example.net:ruben/repo-detect.git")

	s, err := New(ModeOrigin, nil, "https://forgejo.example.net", dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Default()
	if err != nil {
		t.Fatalf("Default: %v", err)
	}
	if got != "ruben/repo-detect" {
		t.Errorf("got %q, want ruben/repo-detect", got)
	}
	if err := s.Check("ruben", "repo-detect"); err != nil {
		t.Errorf("Check del repo detectado: %v", err)
	}
	if err := s.Check("ruben", "otro"); err == nil {
		t.Errorf("Check de otro repo debe fallar")
	}
}
