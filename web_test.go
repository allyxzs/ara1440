package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func i18nKeys(lang string) map[string]bool {
	block := strings.SplitN(paginaHTML, lang+":{", 2)[1]
	block = strings.SplitN(block, "\n}", 2)[0]
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`"([a-z]+)":`).FindAllStringSubmatch(block, -1) {
		keys[m[1]] = true
	}
	return keys
}
func TestTrilingualKeys(t *testing.T) {
	en, pt, es := i18nKeys("en"), i18nKeys("pt"), i18nKeys("es")
	if len(en) < 12 {
		t.Fatalf("few keys %d", len(en))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("missing %s", k)
		}
	}
	if len(pt) != len(en) || len(es) != len(en) {
		t.Fatal("key count mismatch")
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "ara1440-lang", "localStorage"} {
		if !strings.Contains(paginaHTML, s) {
			t.Fatalf("missing %s", s)
		}
	}
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatal(f)
		}
	}
	en, _ := os.ReadFile("README.md")
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") {
		t.Fatal("README links")
	}
}
func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	if h["ok"] != true || h["agente"] != "ara1440" || h["porta"] != float64(14400) {
		t.Fatalf("health %+v", h)
	}
	resp2, err := http.Post(srv.URL+"/api/analyze", "application/json",
		strings.NewReader(`{"name":"t","observations":[{"day":0,"mag":18,"band":"V"},{"day":5,"mag":13,"band":"V"},{"day":20,"mag":15,"band":"V"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp2.StatusCode != 200 {
		t.Fatalf("analyze %d", resp2.StatusCode)
	}
}
