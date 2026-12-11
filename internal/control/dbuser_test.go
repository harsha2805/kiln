package control

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetEnv(t *testing.T) {
	p := filepath.Join(t.TempDir(), ".env")
	in := "APP_NAME=Shop\r\n\r\nDB_CONNECTION=mysql\r\nDB_HOST=127.0.0.1\r\nDB_DATABASE=shop\r\nDB_USERNAME=root\r\n# DB_PASSWORD=old\r\n\r\nMAIL_MAILER=log\r\n"
	os.WriteFile(p, []byte(in), 0o644)
	if err := SetEnv(p, map[string]string{"DB_USERNAME": "shop_app", "DB_PASSWORD": "abc123"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	want := "APP_NAME=Shop\r\n\r\nDB_CONNECTION=mysql\r\nDB_HOST=127.0.0.1\r\nDB_DATABASE=shop\r\nDB_USERNAME=shop_app\r\nDB_PASSWORD=abc123\r\n# DB_PASSWORD=old\r\n\r\nMAIL_MAILER=log\r\n"
	if string(b) != want {
		t.Errorf("got\n%q\nwant\n%q", b, want)
	}
}

func TestSiteUserName(t *testing.T) {
	if got := SiteUserName("chess-analysis"); got != "chess_analysis" {
		t.Errorf("got %q", got)
	}
	a, b := SiteUserName("a-very-long-site-name-that-goes-past-the-limit"), SiteUserName("a-very-long-site-name-that-goes-past-the-other")
	if a == b {
		t.Errorf("two long slugs with the same start share user %s", a)
	}
	if got := SiteUserName("a-very-long-site-name-that-goes-past-the-limit"); len(got) != 32 {
		t.Errorf("not cut to 32: %q", got)
	}
	if got := grantName("my_db%x"); got != `my\_db\%x` {
		t.Errorf("grantName = %q", got)
	}
}

// A new Laravel project's .env lists the MySQL keys commented out.
func TestSetEnvUncomment(t *testing.T) {
	p := filepath.Join(t.TempDir(), ".env")
	in := "APP_URL=http://localhost\n\nDB_CONNECTION=sqlite\n# DB_HOST=127.0.0.1\n# DB_PORT=3306\n# DB_DATABASE=laravel\n# DB_USERNAME=root\n# DB_PASSWORD=\n\nSESSION_DRIVER=database\n"
	os.WriteFile(p, []byte(in), 0o644)
	err := setEnv(p, map[string]string{"APP_URL": "http://shop.test", "DB_CONNECTION": "mysql", "DB_HOST": "127.0.0.1", "DB_PORT": "3317",
		"DB_DATABASE": "shop", "DB_USERNAME": "shop", "DB_PASSWORD": "pw"}, true)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	want := "APP_URL=http://shop.test\n\nDB_CONNECTION=mysql\nDB_HOST=127.0.0.1\nDB_PORT=3317\nDB_DATABASE=shop\nDB_USERNAME=shop\nDB_PASSWORD=pw\n\nSESSION_DRIVER=database\n"
	if string(b) != want {
		t.Errorf("got\n%s\nwant\n%s", b, want)
	}
}
