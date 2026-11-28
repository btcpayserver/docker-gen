package template

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/nginx-proxy/docker-gen/internal/context"
	"github.com/stretchr/testify/require"
)

func TestBTCPayTemplateExtensions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "value")
	require.NoError(t, os.WriteFile(path, []byte("from-file"), 0600))
	entries := []context.RuntimeContainer{
		{Env: map[string]string{"HOSTS": ",first,,second,"}},
		{Env: map[string]string{"HOSTS": ""}},
	}
	tmpl, err := newTemplate("btcpay").Parse(
		`{{read .Path}}|{{coalesceempty nil "" "fallback"}}|{{coalesceempty nil "" 0 "later"}}|` +
			`{{range $key, $entries := groupByMulti .Entries "Env.HOSTS" ","}}{{$key}}={{len $entries}};{{end}}`)
	require.NoError(t, err)
	var output bytes.Buffer
	require.NoError(t, tmpl.Execute(&output, map[string]any{"Path": path, "Entries": entries}))
	require.Equal(t, "from-file|fallback|0|first=1;second=1;", output.String())

	// Reading a directory must propagate an execution error, not silently succeed.
	tmpl, err = newTemplate("read-error").Parse(`{{read .}}`)
	require.NoError(t, err)
	require.Error(t, tmpl.Execute(&bytes.Buffer{}, filepath.Dir(path)))
}
