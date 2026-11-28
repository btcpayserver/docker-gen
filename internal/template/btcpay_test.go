package template

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/nginx-proxy/docker-gen/internal/context"
)

func TestBTCPayTemplateExtensions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "custom.conf")
	if err := os.WriteFile(path, []byte("custom directives\n"), 0600); err != nil {
		t.Fatal(err)
	}
	containers := []*context.RuntimeContainer{
		{Env: map[string]string{"VIRTUAL_HOST": ",shop.example,,api.example,"}},
		{Env: map[string]string{"VIRTUAL_HOST": ""}},
	}
	templateTestList{
		{
			tmpl:     `{{ read . }}`,
			context:  path,
			expected: "custom directives\n",
		},
		{
			tmpl:     `{{ coalesceempty (read .) "fallback" }}`,
			context:  filepath.Join(dir, "missing"),
			expected: "fallback",
		},
		{
			tmpl:     `{{ read . }}`,
			context:  dir,
			expected: errors.New("reading a directory must fail"),
		},
		{
			tmpl:     `{{ coalesceempty nil "" 0 "fallback" }}|{{ coalesceempty nil "" false "fallback" }}`,
			expected: "0|false",
		},
		{
			tmpl:     `{{ range $host, $containers := groupByMulti . "Env.VIRTUAL_HOST" "," }}[{{ $host }}:{{ len $containers }}]{{ end }}`,
			context:  containers,
			expected: "[api.example:1][shop.example:1]",
		},
	}.run(t)
}
