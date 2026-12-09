package render

import (
	"bytes"
	"strings"
	"testing"

	"github.com/harsha2805/kiln/internal/config"
	"github.com/harsha2805/kiln/internal/model"
)

func TestCABundle(t *testing.T) {
	st := fixture(t)
	files, err := Files(st)
	if err != nil {
		t.Fatal(err)
	}
	bundle := files[st.CAFile]
	if n := bytes.Count(bundle, []byte("-----BEGIN CERTIFICATE-----")); n < 100 {
		t.Errorf("cacert.pem has %d certificates, want Mozilla's list (100+)", n)
	}
	ini := string(files[st.PHP[0].INIPath])
	path := `"` + strings.ReplaceAll(st.CAFile, `\`, "/") + `"`
	for _, want := range []string{"curl.cainfo = " + path + "\r\n", "openssl.cafile = " + path + "\r\n"} {
		if !strings.Contains(ini, want) {
			t.Errorf("php.ini lacks %q:\n%s", want, ini)
		}
	}
	again, _ := Files(st)
	if !bytes.Equal(bundle, again[st.CAFile]) {
		t.Error("cacert.pem differs between two renders")
	}
}

// A CA file the user names, in stack.toml or their php.ini, is theirs: kiln's
// line would come later and win, so it isn't written.
func TestCABundleUserOverride(t *testing.T) {
	ini := func(st *model.Stack) string {
		files, err := Files(st)
		if err != nil {
			t.Fatal(err)
		}
		return string(files[st.PHP[0].INIPath])
	}
	got := ini(fixtureWith(t, func(c *config.Stack) { c.PHP.INI["curl.cainfo"] = `"C:/corp/ca.pem"` }))
	if strings.Count(got, "\ncurl.cainfo = ") != 1 || !strings.Contains(got, `curl.cainfo = "C:/corp/ca.pem"`) {
		t.Errorf("stack.toml curl.cainfo should be the only one:\n%s", got)
	}
	if !strings.Contains(got, "openssl.cafile = ") {
		t.Errorf("openssl.cafile should still be set:\n%s", got)
	}

	st := fixture(t)
	p := st.PHP[0]
	text, _ := UserINI(p)
	if err := WriteUserINI(p, text+"\nopenssl.cafile = \"C:/corp/ca.pem\"\n"); err != nil {
		t.Fatal(err)
	}
	got = ini(st)
	if strings.Contains(got, "openssl.cafile = \""+strings.ReplaceAll(st.CAFile, `\`, "/")) {
		t.Errorf("php.ini's openssl.cafile was overridden:\n%s", got)
	}
	if !strings.Contains(got, "curl.cainfo = ") {
		t.Errorf("curl.cainfo should still be set:\n%s", got)
	}
}
