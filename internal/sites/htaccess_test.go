package sites

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Laravel 13's public/.htaccess, as `composer create-project` writes it.
const laravelHtaccess = `<IfModule mod_rewrite.c>
    <IfModule mod_negotiation.c>
        Options -MultiViews -Indexes
    </IfModule>

    RewriteEngine On

    # Handle Authorization Header
    RewriteCond %{HTTP:Authorization} .
    RewriteRule .* - [E=HTTP_AUTHORIZATION:%{HTTP:Authorization}]

    # Handle X-XSRF-Token Header
    RewriteCond %{HTTP:x-xsrf-token} .
    RewriteRule .* - [E=HTTP_X_XSRF_TOKEN:%{HTTP:X-XSRF-Token}]

    # Redirect Trailing Slashes If Not A Folder...
    RewriteCond %{REQUEST_FILENAME} !-d
    RewriteCond %{REQUEST_URI} (.+)/$
    RewriteRule ^ %1 [L,R=301]

    # Send Requests To Front Controller...
    RewriteCond %{REQUEST_FILENAME} !-d
    RewriteCond %{REQUEST_FILENAME} !-f
    RewriteRule ^ index.php [L]
</IfModule>
`

// WordPress's block, as it writes it under Apache.
const wordpressHtaccess = "# BEGIN WordPress\r\n<IfModule mod_rewrite.c>\r\nRewriteEngine On\r\nRewriteRule .* - [E=HTTP_AUTHORIZATION:%{HTTP:Authorization}]\r\n" +
	"RewriteBase /\r\nRewriteRule ^index\\.php$ - [L]\r\nRewriteCond %{REQUEST_FILENAME} !-f\r\nRewriteCond %{REQUEST_FILENAME} !-d\r\nRewriteRule . /index.php [L]\r\n</IfModule>\r\n# END WordPress\r\n"

// symfony/apache-pack's, with its fallback for servers without mod_rewrite.
const symfonyHtaccess = `DirectoryIndex index.php
<IfModule mod_rewrite.c>
    RewriteEngine On
    RewriteCond %{REQUEST_URI}::$0 ^(/.+)/(.*)::\2$
    RewriteRule .* - [E=BASE:%1]
    RewriteCond %{HTTP:Authorization} .+
    RewriteRule ^ - [E=HTTP_AUTHORIZATION:%0]
    RewriteCond %{ENV:REDIRECT_STATUS} =""
    RewriteRule ^index\.php(?:/(.*)|$) %{ENV:BASE}/$1 [R=301,L]
    RewriteCond %{REQUEST_FILENAME} !-f
    RewriteRule ^ %{ENV:BASE}/index.php [L]
</IfModule>
<IfModule !mod_rewrite.c>
    <IfModule mod_alias.c>
        RedirectMatch 307 ^/$ /index.php/
    </IfModule>
</IfModule>
`

func TestHtaccessFrontControllers(t *testing.T) {
	for name, text := range map[string]string{"laravel": laravelHtaccess, "wordpress": wordpressHtaccess} {
		if h := ParseHtaccess(text); !h.Empty() {
			t.Errorf("%s: a front controller should be quiet, got %+v", name, h)
		}
	}
	// Symfony's index.php redirect and %{ENV:BASE} prefix are what kiln can't
	// tell apart from a real rule; they're listed, the fallback isn't.
	h := ParseHtaccess(symfonyHtaccess)
	if slices.ContainsFunc(h.Rules, func(r string) bool { return r == "RedirectMatch 307 ^/$ /index.php/" }) {
		t.Errorf("lines for servers without mod_rewrite should be skipped: %v", h.Rules)
	}
}

func TestHtaccessRules(t *testing.T) {
	text := `RewriteEngine On
RewriteRule ^old-page$ /new-page [R=301,L]
RewriteRule ^shop/(.*)$ store.php?item=$1 [L,QSA]
Redirect 301 /about https://example.com/about
php_value upload_max_filesize 64M
php_flag display_errors off
<Files .env>
    Require all denied
</Files>
Require all granted
AuthType Basic
RewriteRule ^ index.php [L]
`
	h := ParseHtaccess(text)
	if want := []string{"RewriteRule ^old-page$ /new-page [R=301,L]", "RewriteRule ^shop/(.*)$ store.php?item=$1 [L,QSA]", "Redirect 301 /about https://example.com/about"}; !slices.Equal(h.Rules, want) {
		t.Errorf("Rules = %q", h.Rules)
	}
	if want := []string{"upload_max_filesize = 64M", "display_errors = Off"}; !slices.Equal(h.UserINI, want) || len(h.PHP) != 2 {
		t.Errorf("UserINI = %q, PHP = %q", h.UserINI, h.PHP)
	}
	if want := []string{"Require all denied", "AuthType Basic"}; !slices.Equal(h.Access, want) {
		t.Errorf("Access = %q", h.Access)
	}
}

func TestReadHtaccess(t *testing.T) {
	dir := t.TempDir()
	if _, ok := ReadHtaccess(dir); ok {
		t.Error("no file, nothing to say")
	}
	os.WriteFile(filepath.Join(dir, ".htaccess"), []byte(laravelHtaccess), 0o644)
	if _, ok := ReadHtaccess(dir); ok {
		t.Error("Laravel's own file needs no warning")
	}
	os.WriteFile(filepath.Join(dir, ".htaccess"), []byte("Redirect /a /b\n"), 0o644)
	if h, ok := ReadHtaccess(dir); !ok || len(h.Rules) != 1 {
		t.Errorf("ReadHtaccess = %+v, %v", h, ok)
	}
}
