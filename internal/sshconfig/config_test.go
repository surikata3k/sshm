package sshconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `# Global settings
Include ~/.ssh/config.d/*

Host web1 web1.example.com
    # production web server
    HostName 10.0.0.10
    User admin
    IdentityFile ~/.ssh/id_web

Host db
  HostName=db.internal
  Port 2222

Host *.corp
    User corp

Host *
    ServerAliveInterval 30
`

func TestRoundTripPreservesFile(t *testing.T) {
	for _, in := range []string{sample, strings.ReplaceAll(sample, "\n", "\r\n"), "", "Host a\n\tHostName x"} {
		got := Parse(in).String()
		want := in
		if want != "" && !strings.HasSuffix(want, "\n") {
			want += "\n"
		}
		if got != want {
			t.Errorf("round trip changed file:\n--- want\n%q\n--- got\n%q", want, got)
		}
	}
}

func TestHostsSkipsWildcards(t *testing.T) {
	c := Parse(sample)
	var aliases []string
	for _, b := range c.Hosts() {
		aliases = append(aliases, b.Alias())
	}
	if got := strings.Join(aliases, ","); got != "web1,db" {
		t.Fatalf("Hosts() = %s, want web1,db", got)
	}
}

func TestFindAndGet(t *testing.T) {
	c := Parse(sample)
	b, err := c.Find("web1.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if b.Get("hostname") != "10.0.0.10" {
		t.Errorf("HostName = %q", b.Get("hostname"))
	}
	db, _ := c.Find("db")
	if db.Get("HostName") != "db.internal" || db.Get("Port") != "2222" {
		t.Errorf("'=' syntax not parsed: %+v", db.Options())
	}
	if _, err := c.Find("nope"); err == nil {
		t.Error("expected ErrNotFound")
	}
}

func TestSetKeepsIndentAndOtherLines(t *testing.T) {
	c := Parse(sample)
	b, _ := c.Find("db")
	b.Set("Port", "22")
	b.Set("User", "root")
	out := c.String()
	if !strings.Contains(out, "  Port 22\n  User root\n") {
		t.Errorf("unexpected output:\n%s", out)
	}
	if !strings.Contains(out, "  HostName=db.internal\n") {
		t.Error("untouched line was reformatted")
	}
	if !strings.Contains(out, "    # production web server\n") {
		t.Error("comment lost")
	}
}

func TestSetEmptyRemoves(t *testing.T) {
	c := Parse(sample)
	b, _ := c.Find("web1")
	b.Set("User", "")
	if strings.Contains(c.String(), "User admin") {
		t.Error("User not removed")
	}
}

func TestAddGoesBeforeHostStar(t *testing.T) {
	c := Parse(sample)
	b, err := c.Add("new")
	if err != nil {
		t.Fatal(err)
	}
	b.Set("HostName", "1.2.3.4")
	out := c.String()
	iNew, iStar := strings.Index(out, "Host new\n"), strings.Index(out, "Host *\n")
	if iNew < 0 || iNew > iStar {
		t.Fatalf("new host not placed before 'Host *':\n%s", out)
	}
	if !strings.Contains(out, "Host new\n    HostName 1.2.3.4\n\nHost *\n") {
		t.Errorf("unexpected layout:\n%s", out)
	}
	if _, err := c.Add("new"); err == nil {
		t.Error("duplicate alias accepted")
	}
	for _, bad := range []string{"", "a b", "web*", "#x"} {
		if _, err := c.Add(bad); err == nil {
			t.Errorf("invalid alias %q accepted", bad)
		}
	}
}

func TestAddToEmptyFile(t *testing.T) {
	c := Parse("")
	b, _ := c.Add("one")
	b.Set("HostName", "h1")
	b2, _ := c.Add("two")
	b2.Set("User", "u")
	want := "Host one\n    HostName h1\n\nHost two\n    User u\n"
	if got := c.String(); got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestRemoveRenameDuplicate(t *testing.T) {
	c := Parse(sample)
	if err := c.Rename("web1", "web-prod"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c.String(), "Host web-prod web1.example.com\n") {
		t.Error("rename failed")
	}
	d, err := c.Duplicate("web-prod", "web2")
	if err != nil {
		t.Fatal(err)
	}
	if d.Get("HostName") != "10.0.0.10" || d.Get("IdentityFile") != "~/.ssh/id_web" {
		t.Errorf("duplicate options: %+v", d.Options())
	}
	if err := c.Remove("db"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(c.String(), "db.internal") {
		t.Error("remove failed")
	}
	// The re-parsed output must be equivalent.
	if len(Parse(c.String()).Hosts()) != 2 {
		t.Errorf("unexpected hosts after edits:\n%s", c.String())
	}
}

func TestMeta(t *testing.T) {
	c := Parse(sample)
	b, _ := c.Find("db")
	b.SetMeta(Meta{Tags: []string{"Prod", " db ", "prod"}, Favorite: true})
	if !strings.Contains(c.String(), "Host db\n  #sshm tags=db,prod fav\n  HostName=db.internal\n") {
		t.Errorf("meta line not written as expected:\n%s", c.String())
	}
	m := Parse(c.String()).Blocks[1].Meta()
	if !m.Favorite || !m.HasTag("PROD") || len(m.Tags) != 2 {
		t.Errorf("meta not read back: %+v", m)
	}
	b.SetMeta(Meta{})
	if strings.Contains(c.String(), "#sshm") {
		t.Error("empty meta not removed")
	}
}

func TestSaveCreatesBackups(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte(sample), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(path, c); err != nil { // unchanged: no backup
		t.Fatal(err)
	}
	if n := len(Backups(path)); n != 0 {
		t.Fatalf("backup created for unchanged file: %d", n)
	}
	b, _ := c.Add("x")
	b.Set("HostName", "y")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	bs := Backups(path)
	if len(bs) != 1 {
		t.Fatalf("want 1 backup, got %d", len(bs))
	}
	old, _ := os.ReadFile(bs[0])
	if string(old) != sample {
		t.Error("backup content differs from original")
	}
	got, _ := os.ReadFile(path)
	if !strings.Contains(string(got), "Host x\n") {
		t.Error("new content not saved")
	}
}

func TestLoadMissingFile(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "missing"))
	if err != nil || len(c.Blocks) != 0 {
		t.Fatalf("Load(missing) = %v, %v", c, err)
	}
}
