package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestIsNewer(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"0.4.1", "0.4.0", true},
		{"0.5.0", "0.4.9", true},
		{"1.0.0", "0.9.9", true},
		{"0.4.0", "0.4.0", false},
		{"0.4.0", "0.4.1", false},
		{"0.10.0", "0.9.0", true}, // numeric, not string compare
		{"v0.4.1", "0.4.0", true},
		{"0.4.0", "0.4.0-dev+abc1234", true}, // dev build of 0.4.0 is older than 0.4.0
		{"0.4.0", "0.4.1-dev+abc1234", false},
		{"0.4.1", "dev", false}, // local builds never get update prompts
		{"garbage", "0.4.0", false},
	}
	for _, c := range cases {
		if got := IsNewer(c.latest, c.current); got != c.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

func TestLatestAndDownload(t *testing.T) {
	installer := []byte("fake installer bytes")
	sum := sha256.Sum256(installer)
	digest := hex.EncodeToString(sum[:])

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/latest":
			if r.Header.Get("User-Agent") != "test-agent" {
				t.Errorf("missing user agent")
			}
			fmt.Fprintf(w, `{"tag_name":"v0.4.1","html_url":"https://example/rel","assets":[
				{"name":"cs2-better-autodirector.exe","size":1,"browser_download_url":"%[1]s/dl/other"},
				{"name":"CS2BetterAutoDirector-Setup.exe","size":%[2]d,"browser_download_url":"%[1]s/dl/setup","digest":"sha256:%[3]s"}]}`,
				srv.URL, len(installer), digest)
		case "/dl/setup":
			w.Write(installer)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	rel, err := Latest(ctx, srv.Client(), srv.URL+"/releases/latest", "test-agent")
	if err != nil {
		t.Fatal(err)
	}
	if rel.Version != "0.4.1" || rel.InstallerURL != srv.URL+"/dl/setup" || rel.InstallerSHA256 != digest {
		t.Fatalf("unexpected release: %+v", rel)
	}

	dir := t.TempDir()
	path, err := Download(ctx, srv.Client(), rel, dir, srv.URL+"/dl/", "test-agent")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != string(installer) {
		t.Fatal("downloaded content differs")
	}

	// Wrong checksum must be rejected and the file removed
	bad := *rel
	bad.InstallerSHA256 = "00"
	if _, err := Download(ctx, srv.Client(), &bad, t.TempDir(), srv.URL+"/dl/", "test-agent"); err == nil {
		t.Fatal("expected checksum error")
	}

	// URL outside the allowed prefix must be rejected
	if _, err := Download(ctx, srv.Client(), rel, t.TempDir(), "https://github.com/zGLados/", "test-agent"); err == nil {
		t.Fatal("expected URL error")
	}
}

func TestLatestRejectsPrerelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"tag_name":"v0.5.0","prerelease":true}`)
	}))
	defer srv.Close()
	if _, err := Latest(context.Background(), srv.Client(), srv.URL, "x"); err == nil {
		t.Fatal("prerelease must not be offered")
	}
}
