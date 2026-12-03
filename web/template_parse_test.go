package web

import (
	"bytes"
	"html/template"
	"io/fs"
	"strings"
	"testing"
)

// TestAllTemplatesParseAndProtocolFormsDefined mirrors the production
// getHtmlTemplate() walk over the entire embedded htmlFS, but — unlike production,
// which silently ignores ParseFS errors — it FAILS on any parse error and then
// asserts every protocol form's {{define}} resolved. This catches a broken or
// mis-named per-protocol form (e.g. form/protocol/sstp.html) that would otherwise
// only surface as a runtime 500 when the inbound modal renders {{template "form/x"}}.
func TestAllTemplatesParseAndProtocolFormsDefined(t *testing.T) {
	funcMap := template.FuncMap{
		"i18n": func(key string, args ...string) (string, error) { return "", nil },
	}
	tpl := template.New("").Funcs(funcMap)
	walkErr := fs.WalkDir(htmlFS, "html", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		newT, perr := tpl.ParseFS(htmlFS, path+"/*.html")
		if perr != nil {
			if strings.Contains(perr.Error(), "matches no files") {
				return nil
			}
			t.Errorf("ParseFS %s/*.html: %v", path, perr)
			return nil
		}
		tpl = newT
		return nil
	})
	if walkErr != nil {
		t.Fatalf("walk htmlFS: %v", walkErr)
	}
	for _, name := range []string{"form/ssh", "form/mtproto", "form/wgc", "form/ikev2", "form/sstp", "form/openconnect", "form/openvpn", "form/pptp", "form/l2tp", "form/anytls", "form/tuic", "form/naive",
		"form/inbound", "form/inbound/legacy", "form/legacy/openvpn", "form/legacy/vless", "form/legacy/ssh"} {
		if tpl.Lookup(name) == nil {
			t.Errorf("template %q not defined — its protocol form failed to parse or is mis-named", name)
		}
	}
}

// TestEditedTemplatesParse guards the Go-template syntax of the HTML templates that
// carry the multi-select / bulk-ops / export UI.
func TestEditedTemplatesParse(t *testing.T) {
	funcMap := template.FuncMap{
		"i18n": func(key string, args ...string) (string, error) { return "", nil },
	}
	files := []string{
		"html/inbounds.html",
		"html/clients.html",
		"html/component/clientActions.html",
		"html/component/clientActionIcons.html",
		"html/component/bulkOpsModal.html",
		"html/modals/client_membership_modal.html",
		"html/index.html",
		"html/admins.html",
		"html/modals/admin_modal.html",
		"html/component/aSidebar.html",
	}
	for _, f := range files {
		b, err := htmlFS.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if _, err := template.New(f).Funcs(funcMap).Parse(string(b)); err != nil {
			t.Errorf("%s failed to parse: %v", f, err)
		}
	}
}

// TestSidebarBrandingResolvesBasePath renders the sidebar component with data and
// asserts that the branded crest and its panel link are rendered with base_path.
func TestSidebarBrandingResolvesBasePath(t *testing.T) {
	funcMap := template.FuncMap{
		"i18n": func(key string, args ...string) (string, error) { return "", nil },
	}
	b, err := htmlFS.ReadFile("html/component/aSidebar.html")
	if err != nil {
		t.Fatalf("read aSidebar.html: %v", err)
	}
	tpl, err := template.New("aSidebar").Funcs(funcMap).Parse(string(b))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var buf bytes.Buffer
	data := map[string]any{"base_path": "/test/", "request_uri": "/test/panel/"}
	if err := tpl.ExecuteTemplate(&buf, "component/aSidebar", data); err != nil {
		t.Fatalf("execute: %v", err)
	}
	// html/template escapes slashes in attribute values as \/; normalize that
	// representation before asserting the rendered URL.
	out := strings.ReplaceAll(buf.String(), `\/`, "/")
	if !strings.Contains(out, `href="/test/panel/"`) {
		t.Errorf("sidebar brand link not resolved with base_path; output:\n%s", out)
	}
	if !strings.Contains(out, `aria-label="AMIN-UI"`) {
		t.Errorf("AMIN-UI accessible brand label missing from sidebar; output:\n%s", out)
	}
	if !strings.Contains(out, `src="/test/assets/img/amin-brand-crown-logo-dedicated.png"`) {
		t.Errorf("AMIN-UI crowned brand image did not resolve with base_path; output:\n%s", out)
	}
	if !strings.Contains(out, `alt="AMIN"`) {
		t.Errorf("AMIN-UI brand image is missing its alternative text; output:\n%s", out)
	}
	if strings.Contains(out, "<no value>") {
		t.Errorf("template produced <no value> — data not threaded into the component")
	}
}
