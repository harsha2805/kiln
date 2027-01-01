package control

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// wampDir makes a WampServer folder: version folders with a mysqld.exe, a
// my.ini and a data folder each.
func wampDir(t *testing.T, conf string, builds map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	write := func(text string, parts ...string) {
		p := filepath.Join(append([]string{dir}, parts...)...)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("", "wampmanager.exe")
	write(conf, "wampmanager.conf")
	for home, ini := range builds { // "mysql/mysql8.4.7"
		write("", "bin", home, "bin", "mysqld.exe")
		write("", "bin", home, "data", "ibdata1")
		write(ini, "bin", home, "my.ini")
	}
	os.MkdirAll(filepath.Join(dir, "www"), 0o755)
	return dir
}

func TestWampServers(t *testing.T) {
	conf := "[mysql]\r\nmysqlVersion = \"8.4.7\"\r\n[mariadb]\r\nmariadbVersion =\"11.4.9\"\r\n"
	dir := wampDir(t, conf, map[string]string{
		"mysql/mysql8.4.7":      "[client]\nport=3306\n[wampmysqld64]\nport=3308\nlower-case-table-names = 2\n;innodb_page_size=4K\nsql_mode=\"\"\n",
		"mysql/mysql9.1.0":      "[wampmysqld64]\nport=3308\n",
		"mariadb/mariadb11.4.9": "[wampmariadb64]\nport =3306\ninnodb_data_file_path=ibdata1:12M:autoextend:max:500M\n",
	})
	got := wampServers(dir)
	if len(got) != 2 {
		t.Fatalf("wampServers found %d servers, want 2", len(got))
	}
	// MariaDB is on 3306 here, so it comes first.
	if want := filepath.Join(dir, "bin", "mariadb", "mariadb11.4.9", "data"); got[0].DataDir != want {
		t.Errorf("first server's data = %s, want %s", got[0].DataDir, want)
	}
	if want := []string{"--innodb_data_file_path=ibdata1:12M:autoextend:max:500M"}; !slices.Equal(got[0].args, want) {
		t.Errorf("MariaDB args = %q, want %q", got[0].args, want)
	}
	// The MySQL in use, not the newest one there.
	if want := filepath.Join(dir, "bin", "mysql", "mysql8.4.7", "bin"); got[1].bin != want {
		t.Errorf("MySQL = %s, want %s", got[1].bin, want)
	}
	if want := []string{"--lower_case_table_names=2"}; !slices.Equal(got[1].args, want) {
		t.Errorf("MySQL args = %q, want %q", got[1].args, want)
	}
	if got[0].loose || !got[1].loose {
		t.Errorf("strict mode off: MariaDB %v, MySQL %v; want only MySQL's", got[0].loose, got[1].loose)
	}
}

func TestWampServersWithoutConf(t *testing.T) {
	dir := wampDir(t, "", map[string]string{"mysql/mysql8.0.31": "[wampmysqld64]\nport=3306\n"})
	if got := wampServers(dir); len(got) != 1 || filepath.Base(filepath.Dir(got[0].bin)) != "mysql8.0.31" {
		t.Errorf("wampServers = %+v", got)
	}
}

// WampServer has a www and a bin\mysql like Laragon; neither may pass for the other.
func TestFindImportKind(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "stack.toml"), []byte("www = \"www\"\n[services]\nmysql = \"off\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(root, "www"), 0o755)
	wamp := wampDir(t, "", map[string]string{"mysql/mysql8.4.7": ""})
	for _, n := range []string{"shop", "wampthemes", "wamplangues"} {
		os.MkdirAll(filepath.Join(wamp, "www", n), 0o755)
	}
	laragon := t.TempDir()
	os.MkdirAll(filepath.Join(laragon, "www"), 0o755)
	os.MkdirAll(filepath.Join(laragon, "bin", "mysql"), 0o755)
	xampp := t.TempDir()
	os.MkdirAll(filepath.Join(xampp, "htdocs"), 0o755)
	os.MkdirAll(filepath.Join(xampp, "mysql", "bin"), 0o755)
	os.WriteFile(filepath.Join(xampp, "mysql", "bin", "mysqld.exe"), nil, 0o644)
	for dir, want := range map[string]string{wamp: "WampServer", laragon: "Laragon", xampp: "XAMPP"} {
		src, err := FindImport(t.Context(), root, dir)
		if err != nil {
			t.Errorf("%s: %v", want, err)
			continue
		}
		if src.Kind != want || src.StopHint == "" {
			t.Errorf("kind = %q (stop hint %q), want %s", src.Kind, src.StopHint, want)
		}
		if want == "WampServer" && (len(src.Projects) != 1 || src.Projects[0].Name != "shop") {
			t.Errorf("WampServer projects = %+v, want only shop", src.Projects)
		}
	}
	if _, err := FindImport(t.Context(), root, t.TempDir()); err == nil {
		t.Error("an empty folder should be refused")
	}
}

func TestAddDatabases(t *testing.T) {
	src := &ImportSource{}
	src.addDatabases("MySQL 8.4.7", []ImportDB{{Name: "dup"}, {Name: "shop"}})
	src.addDatabases("MariaDB 11.4.9", []ImportDB{{Name: "blog"}, {Name: "Dup"}})
	var ids []string
	for _, d := range src.Databases {
		ids = append(ids, d.ID)
	}
	if want := []string{"dup", "shop", "blog", "Dup (MariaDB 11.4.9)"}; !slices.Equal(ids, want) {
		t.Errorf("IDs = %q, want %q", ids, want)
	}
}
