package control

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecodeSchema(t *testing.T) {
	for in, want := range map[string]string{"shop": "shop", "my@002dshop": "my-shop", "a@0020b": "a b"} {
		if got := decodeSchema(in); got != want {
			t.Errorf("decodeSchema(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDataDirSchemas(t *testing.T) {
	dir := t.TempDir()
	for _, d := range []string{"mysql", "sys", "performance_schema", "phpmyadmin", "test", "#innodb_temp", "shop", "my@002dblog"} {
		os.MkdirAll(filepath.Join(dir, d), 0o755)
	}
	os.WriteFile(filepath.Join(dir, "shop", "orders.ibd"), make([]byte, 1000), 0o644)
	os.WriteFile(filepath.Join(dir, "ibdata1"), nil, 0o644)
	got := dataDirSchemas(dir)
	if len(got) != 2 || got[0].Name != "my-blog" || got[1].Name != "shop" || got[1].Size != 1000 {
		t.Errorf("dataDirSchemas = %+v", got)
	}
}

func TestLaragonMySQL(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{`bin\mysql\mysql-8.4.3-winx64\bin`, `bin\mysql\mysql-5.7.44-winx64\bin`, `data\mysql-8.4`} {
		os.MkdirAll(filepath.Join(dir, p), 0o755)
	}
	os.WriteFile(filepath.Join(dir, `bin\mysql\mysql-8.4.3-winx64\bin\mysqld.exe`), nil, 0o644)
	os.WriteFile(filepath.Join(dir, `bin\mysql\mysql-5.7.44-winx64\bin\mysqld.exe`), nil, 0o644)
	os.WriteFile(filepath.Join(dir, `data\mysql-8.4\ibdata1`), nil, 0o644)
	bin, data := laragonMySQL(dir)
	if bin != filepath.Join(dir, `bin\mysql\mysql-8.4.3-winx64\bin`) || data != filepath.Join(dir, `data\mysql-8.4`) {
		t.Errorf("laragonMySQL = %s, %s", bin, data)
	}
}

func TestFilterDump(t *testing.T) {
	in := "/*M!999999\\- enable the sandbox mode */ \n" +
		"CREATE TABLE `t` (`a` int) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci;\n" +
		"INSERT INTO `t` VALUES ('utf8mb4_uca1400_ai_ci');\n" +
		"-- last line without a newline"
	var out bytes.Buffer
	var seen int64
	if err := filterDump(strings.NewReader(in), &out, true, func(n int64) { seen = n }); err != nil {
		t.Fatal(err)
	}
	want := "CREATE TABLE `t` (`a` int) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;\n" +
		"INSERT INTO `t` VALUES ('utf8mb4_uca1400_ai_ci');\n" +
		"-- last line without a newline"
	if out.String() != want {
		t.Errorf("filterDump from MariaDB =\n%s", out.String())
	}
	if seen != int64(len(in)) {
		t.Errorf("progress = %d, want %d", seen, len(in))
	}
	out.Reset()
	filterDump(strings.NewReader(in), &out, false, func(int64) {})
	if out.String() != in {
		t.Error("a MySQL dump should pass through unchanged")
	}
}

func TestFilterDumpSQLMode(t *testing.T) {
	in := "/*!50003 SET sql_mode              = 'NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION' */ ;\n" +
		"/*!50003 SET sql_mode              = 'STRICT_TRANS_TABLES,NO_AUTO_CREATE_USER' */ ;\n" +
		"INSERT INTO `t` VALUES ('NO_AUTO_CREATE_USER');\n"
	var out bytes.Buffer
	filterDump(strings.NewReader(in), &out, false, func(int64) {})
	want := "/*!50003 SET sql_mode              = 'NO_ENGINE_SUBSTITUTION' */ ;\n" +
		"/*!50003 SET sql_mode              = 'STRICT_TRANS_TABLES' */ ;\n" +
		"INSERT INTO `t` VALUES ('NO_AUTO_CREATE_USER');\n"
	if out.String() != want {
		t.Errorf("filterDump =\n%s", out.String())
	}
}

func TestFilterDumpDefiner(t *testing.T) {
	in := "/*!50013 DEFINER=`shop`@`localhost` SQL SECURITY DEFINER */\n" +
		"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`%`*/ /*!50003 TRIGGER `t_ai` AFTER INSERT ON `t` FOR EACH ROW SET @a = 1 */;;\n" +
		"CREATE DEFINER=`skip-grants user`@`skip-grants host` PROCEDURE `p`()\n" +
		"/*!50003 CREATE*/ /*!50017 DEFINER=``*/ /*!50003 TRIGGER t2 */;;\n" +
		"/*!50001 CREATE ALGORITHM=UNDEFINED DEFINER=`editor` SQL SECURITY DEFINER VIEW `v` AS select 1 */;\n" +
		"/*!50013 DEFINER=root@localhost SQL SECURITY DEFINER */\n" +
		"INSERT INTO `t` VALUES ('DEFINER=`x`@`y`');\n"
	var out bytes.Buffer
	filterDump(strings.NewReader(in), &out, false, func(int64) {})
	want := "/*!50013 DEFINER=CURRENT_USER SQL SECURITY DEFINER */\n" +
		"/*!50003 CREATE*/ /*!50017 DEFINER=CURRENT_USER*/ /*!50003 TRIGGER `t_ai` AFTER INSERT ON `t` FOR EACH ROW SET @a = 1 */;;\n" +
		"CREATE DEFINER=CURRENT_USER PROCEDURE `p`()\n" +
		"/*!50003 CREATE*/ /*!50017 DEFINER=CURRENT_USER*/ /*!50003 TRIGGER t2 */;;\n" +
		"/*!50001 CREATE ALGORITHM=UNDEFINED DEFINER=CURRENT_USER SQL SECURITY DEFINER VIEW `v` AS select 1 */;\n" +
		"/*!50013 DEFINER=CURRENT_USER SQL SECURITY DEFINER */\n" +
		"INSERT INTO `t` VALUES ('DEFINER=`x`@`y`');\n"
	if out.String() != want {
		t.Errorf("filterDump =\n%s", out.String())
	}
}

func TestLocalDBHost(t *testing.T) {
	for env, want := range map[string]bool{"": true, "127.0.0.1": true, "localhost": true, "db.example.com": false, "10.0.0.5": false} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, ".env"), []byte("DB_CONNECTION=mysql\nDB_HOST="+env+"\n"), 0o644)
		if got := localDBHost(dir); got != want {
			t.Errorf("DB_HOST=%q: localDBHost = %v", env, got)
		}
	}
	wp := t.TempDir()
	os.WriteFile(filepath.Join(wp, "wp-config.php"), []byte("<?php define('DB_HOST', 'localhost:3306');"), 0o644)
	if !localDBHost(wp) {
		t.Error("localhost:3306 is local")
	}
}

func TestSetWPLogin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wp-config.php")
	os.WriteFile(path, []byte("<?php\ndefine( 'DB_NAME', 'blog' );\ndefine( 'DB_USER', 'root' );\ndefine( 'DB_PASSWORD', '' );\ndefine(\"DB_HOST\", \"localhost\");\n"), 0o644)
	if err := setWPLogin(path, "blog", `a$1'b\`, "127.0.0.1:3307"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	for _, want := range []string{"define( 'DB_NAME', 'blog' );", "define( 'DB_USER', 'blog' );", `define( 'DB_PASSWORD', 'a$1\'b\\' );`, `define("DB_HOST", '127.0.0.1:3307');`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("wp-config.php lacks %s:\n%s", want, b)
		}
	}
	os.WriteFile(path, []byte("<?php\n"), 0o644)
	if setWPLogin(path, "u", "p", "h") == nil {
		t.Error("a wp-config.php without the defines should be an error")
	}
}

func TestProjectDB(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".env"), []byte("DB_CONNECTION=mysql\nDB_DATABASE=shop\n"), 0o644)
	if got := projectDB(dir); got != "shop" {
		t.Errorf("projectDB(.env) = %q", got)
	}
	wp := t.TempDir()
	os.WriteFile(filepath.Join(wp, "wp-config.php"), []byte("<?php define('DB_NAME', 'blog');"), 0o644)
	if got := projectDB(wp); got != "blog" {
		t.Errorf("projectDB(wp-config.php) = %q", got)
	}
	os.WriteFile(filepath.Join(dir, ".env"), []byte("DB_CONNECTION=sqlite\n"), 0o644)
	if got := projectDB(dir); got != "" {
		t.Errorf("projectDB(sqlite) = %q", got)
	}
}
