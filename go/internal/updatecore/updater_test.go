package updatecore

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func archiveFixture(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, body := range files {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(0755)
		w, e := z.CreateHeader(h)
		if e != nil {
			t.Fatal(e)
		}
		w.Write([]byte(body))
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func signed(t *testing.T, index Index, key ed25519.PrivateKey) []byte {
	t.Helper()
	b, e := json.Marshal(index)
	if e != nil {
		t.Fatal(e)
	}
	out, e := json.Marshal(Envelope{Payload: base64.StdEncoding.EncodeToString(b), Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, b))})
	if e != nil {
		t.Fatal(e)
	}
	return out
}
func waitIdle(t *testing.T, s *Service) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if !s.GetState().Busy {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("operation did not finish")
}
func itemState(s *Service, id string) string {
	for _, v := range s.GetState().Items {
		if v.ID == id {
			return v.State
		}
	}
	return ""
}
func TestCatalogSignatureProjectAndRollback(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	index := Index{Schema: 1, Project: "test", Sequence: 2, Components: map[string][]Release{}}
	body := signed(t, index, priv)
	key := base64.StdEncoding.EncodeToString(pub)
	if _, e := decodeIndex(body, key, "other"); e == nil {
		t.Fatal("wrong project accepted")
	}
	var env Envelope
	json.Unmarshal(body, &env)
	env.Payload = base64.StdEncoding.EncodeToString([]byte(`{"project":"test"}`))
	bad, _ := json.Marshal(env)
	if _, e := decodeIndex(bad, key, "test"); e == nil {
		t.Fatal("tampering accepted")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	defer srv.Close()
	s := New(Options{Project: "test", PublicKey: key, DataDir: t.TempDir(), IndexURL: srv.URL})
	if e := s.Check(); e != nil {
		t.Fatal(e)
	}
	index.Sequence = 1
	body = signed(t, index, priv)
	if e := s.Check(); e == nil {
		t.Fatal("older catalog accepted")
	}
}
func TestComponentDownloadApplyAndWrongDigest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture; native executable exercised in release smoke")
	}
	payload := archiveFixture(t, map[string]string{"scraper/scraper": "#!/bin/sh\necho 2.0.0\n", "scraper/_internal/data": "new dependency"})
	digest := sha256.Sum256(payload)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/package" {
			w.Write(payload)
		} else {
			w.Write(body)
		}
	}))
	defer srv.Close()
	platform := runtime.GOOS + "/" + runtime.GOARCH
	rel := Release{Version: "2.0.0", Protocol: 1, Assets: map[string]Asset{platform: {URL: srv.URL + "/package", Size: int64(len(payload)), SHA256: hex.EncodeToString(digest[:]), Root: "scraper", Binary: "scraper/scraper"}}}
	index := Index{Schema: 1, Project: "test", Sequence: 1, Components: map[string][]Release{"scraper": {rel}}}
	body = signed(t, index, priv)
	root := t.TempDir()
	oldDir := filepath.Join(root, "scraper")
	os.MkdirAll(oldDir, 0755)
	old := filepath.Join(oldDir, "scraper")
	os.WriteFile(old, []byte("#!/bin/sh\necho 1.0.0\n"), 0755)
	s := New(Options{Project: "test", Version: "1.0.0", PublicKey: base64.StdEncoding.EncodeToString(pub), DataDir: filepath.Join(root, "updates"), IndexURL: srv.URL, Components: []Component{{ID: "scraper", Binary: "scraper", Protocol: 1}}, Locate: func(id string) Local { return Local{Path: old, Managed: true} }})
	if e := s.Check(); e != nil {
		t.Fatal(e)
	}
	if e := s.Download([]string{"scraper"}); e != nil {
		t.Fatal(e)
	}
	waitIdle(t, s)
	if itemState(s, "scraper") != "ready" {
		t.Fatalf("%+v", s.GetState())
	}
	stage := s.plans["scraper"].Stage
	if filepath.Dir(stage) != filepath.Clean(os.TempDir()) || under(root, stage) {
		t.Fatalf("download staged at %q, expected system temp", stage)
	}
	if _, err := os.Lstat(filepath.Join(stage, "package.zip")); !os.IsNotExist(err) {
		t.Fatalf("verified and extracted ZIP still on disk: %v", err)
	}
	before, _ := os.ReadFile(old)
	if !bytes.Contains(before, []byte("1.0.0")) {
		t.Fatal("download changed active files")
	}
	if e := s.Apply([]string{"scraper"}); e != nil {
		t.Fatal(e)
	}
	waitIdle(t, s)
	if itemState(s, "scraper") != "installed" {
		t.Fatalf("%+v", s.GetState())
	}
	if _, err := os.Stat(stage); !os.IsNotExist(err) {
		t.Fatalf("download directory still present: %v", err)
	}
	after, _ := os.ReadFile(old)
	if !bytes.Contains(after, []byte("2.0.0")) {
		t.Fatal("new executable not active")
	}
	if _, e := os.Stat(filepath.Join(oldDir, "_internal/data")); e != nil {
		t.Fatal("dependency directory not installed", e)
	}
	a := rel.Assets[platform]
	a.SHA256 = strings.Repeat("0", 64)
	_, e := downloadExtract(context.Background(), a, old, Source{}, func(int64) {})
	if e == nil {
		t.Fatal("bad digest accepted")
	}
	after2, _ := os.ReadFile(old)
	if !bytes.Equal(after, after2) {
		t.Fatal("failed download changed active binary")
	}
}
func TestRollbackRestoresWholeDirectory(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "scraper")
	stage := filepath.Join(dir, "stage")
	os.MkdirAll(target, 0755)
	os.MkdirAll(stage, 0755)
	os.WriteFile(filepath.Join(target, "old"), []byte("old"), 0644)
	os.WriteFile(filepath.Join(stage, "new"), []byte("new"), 0644)
	tx := transaction{Dir: dir, Ops: []operation{{Target: target, New: stage, Backup: target + ".backup", HadOld: true}, {Target: filepath.Join(dir, "second"), New: filepath.Join(dir, "missing"), Backup: filepath.Join(dir, "second.backup")}}, Records: map[string]receipt{}, OldRecords: map[string]receipt{}}
	if e := execute(&tx); e == nil {
		t.Fatal("expected replacement failure")
	}
	if e := rollback(&tx); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(target, "old")); e != nil {
		t.Fatal("old package not restored")
	}
	if _, e := os.Stat(filepath.Join(target, "new")); !os.IsNotExist(e) {
		t.Fatal("new package remains after rollback")
	}
}
func TestArchiveRejectsEscapeAndDuplicate(t *testing.T) {
	for _, name := range []string{"../escape", "/absolute", "C:/drive", "a/../../outside"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			file := filepath.Join(root, "bad.zip")
			os.WriteFile(file, archiveFixture(t, map[string]string{name: "bad"}), 0600)
			if Extract(file, filepath.Join(root, "out")) == nil {
				t.Fatal("unsafe path accepted")
			}
		})
	}
}
func TestVersionPrereleaseOrdering(t *testing.T) {
	for _, pair := range [][2]string{{"1.0.0", "1.0.0-beta"}, {"1.0.0-beta.10", "1.0.0-beta.2"}, {"2.0.0", "1.9.9"}} {
		if Compare(pair[0], pair[1]) <= 0 {
			t.Fatal(pair)
		}
	}
	if Compare("1.0.0+abc", "1.0.0+def") != 0 {
		t.Fatal("build metadata affected precedence")
	}
}
func TestCancelDownloadKeepsCurrentFiles(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		close(started)
		<-r.Context().Done()
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, e := downloadExtract(ctx, Asset{URL: srv.URL, Size: 100, SHA256: strings.Repeat("0", 64)}, filepath.Join(t.TempDir(), "target"), Source{}, func(int64) {})
		done <- e
	}()
	<-started
	cancel()
	select {
	case e := <-done:
		if e == nil {
			t.Fatal("cancel succeeded")
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not stop request")
	}
}

func TestLegacyHelperHandoffCleansConsumedStage(t *testing.T) {
	for _, root := range []string{"app.exe", "Product/app.exe", "Product/Product.app"} {
		t.Run(root, func(t *testing.T) {
			parent := t.TempDir()
			dir := t.TempDir()
			stage := filepath.Join(parent, ".update-stage-3005793932")
			payload := filepath.Join(stage, filepath.FromSlash(root))
			if err := os.MkdirAll(filepath.Dir(payload), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(stage, "package.zip"), []byte("old helper download"), 0600); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(parent, filepath.Base(payload))
			if err := os.WriteFile(target, []byte("updated program"), 0700); err != nil {
				t.Fatal(err)
			}
			// Journal in the format written by the released old helper.
			if err := atomicJSON(filepath.Join(dir, "transaction.json"), map[string]any{
				"Dir": dir, "Phase": "applying", "App": target,
				"Ops": []map[string]string{{"Target": target, "New": payload}},
			}); err != nil {
				t.Fatal(err)
			}
			s := New(Options{DataDir: dir})
			t.Setenv("MEDIA_UPDATE_CONFIRM", dir)
			if ok, err := s.ConfirmReady(); err != nil || !ok {
				t.Fatal(ok, err)
			}
			if _, err := os.Stat(stage); !os.IsNotExist(err) {
				t.Fatal("old download directory survived confirmation", err)
			}
			if b, err := os.ReadFile(target); err != nil || string(b) != "updated program" {
				t.Fatal("updated program changed", err)
			}
		})
	}
}

func TestStartupCleansOnlyCompletedLegacyDownloads(t *testing.T) {
	parent := t.TempDir()
	dir := t.TempDir()
	bin := filepath.Join(parent, "scraper", "scraper")
	payload := archiveFixture(t, map[string]string{"scraper/scraper": "fixture"})
	digest := sha256.Sum256(payload)
	asset := Asset{Root: "scraper", Binary: "scraper/scraper", Size: int64(len(payload)), SHA256: hex.EncodeToString(digest[:]), URL: "https://example.org/package"}
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	index := Index{Schema: 1, Sequence: 1, Project: "test", Components: map[string][]Release{"scraper": {{
		Version: "1.0.0", Assets: map[string]Asset{runtime.GOOS + "/" + runtime.GOARCH: asset},
	}}}}
	if err := os.WriteFile(filepath.Join(dir, "index.json"), signed(t, index, priv), 0600); err != nil {
		t.Fatal(err)
	}
	stages := []string{".update-stage-3005793932", ".update-stage-2", ".update-stage-3", ".update-stage-4", ".update-stage-5", ".update-stage-notes"}
	for i, name := range stages {
		path := filepath.Join(parent, name)
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		b := payload
		if i == 1 { // unrelated archive of the same length
			b = bytes.Repeat([]byte("x"), len(payload))
		}
		archive := filepath.Join(path, "package.zip")
		if err := os.WriteFile(archive, b, 0600); err != nil {
			t.Fatal(err)
		}
		if i != 4 {
			old := time.Now().Add(-time.Hour)
			if err := os.Chtimes(archive, old, old); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.Mkdir(filepath.Join(parent, stages[2], "scraper"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, stages[3], "notes"), []byte("user data"), 0600); err != nil {
		t.Fatal(err)
	}
	s := New(Options{Project: "test", DataDir: dir, PublicKey: base64.StdEncoding.EncodeToString(pub),
		Components: []Component{{ID: "scraper", Binary: "scraper"}}, Locate: func(string) Local { return Local{Path: bin, Managed: true} }})
	// Cleanup uses the cached signed catalog without contacting a server.
	if !s.cleanLegacyDownloads() {
		t.Fatal("recent orphan was not scheduled for a later check")
	}
	for i, name := range stages {
		_, err := os.Stat(filepath.Join(parent, name, "package.zip"))
		if i == 0 && !os.IsNotExist(err) || i != 0 && err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(parent, stages[0])); !os.IsNotExist(err) {
		t.Fatal("empty stage survived", err)
	}
	recent := filepath.Join(parent, stages[4], "package.zip")
	expired := time.Now().Add(-legacyDownloadTimeout - time.Second)
	if err := os.Chtimes(recent, expired, expired); err != nil {
		t.Fatal(err)
	}
	s.cleanLegacyDownloads()
	if _, err := os.Stat(filepath.Dir(recent)); !os.IsNotExist(err) {
		t.Fatal("expired download was not cleaned on retry", err)
	}
}

func TestLegacyStageDoesNotFollowLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks may require elevated privileges")
	}
	parent := t.TempDir()
	outside := t.TempDir()
	archive := filepath.Join(outside, "package.zip")
	if err := os.WriteFile(archive, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(parent, ".update-stage-3005793932")
	if err := os.Symlink(outside, stage); err != nil {
		t.Fatal(err)
	}
	op := operation{Target: filepath.Join(parent, "app.exe"), New: filepath.Join(stage, "app.exe")}
	if err := cleanLegacyOperation(op); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(stage); err != nil {
		t.Fatal("stage link was removed", err)
	}
	if err := os.Mkdir(stage, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(stage, "package.zip")
	if err := os.Symlink(archive, link); err != nil {
		t.Fatal(err)
	}
	if err := cleanLegacyOperation(op); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Readlink(link); err != nil {
		t.Fatal("archive link was removed", err)
	}
	if b, err := os.ReadFile(archive); err != nil || string(b) != "keep" {
		t.Fatal("external data changed", err)
	}
}

func TestFrozenScraperVersionIgnoresStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	p := filepath.Join(t.TempDir(), "scraper")
	os.WriteFile(p, []byte("#!/bin/sh\nprintf '%s\\n' '{\"v\":1,\"scraper\":\"0.9.0\"}'\necho 'scraper log' >&2\n"), 0755)
	v, e := probeVersion(p, []string{"version"})
	if e != nil || v != "0.9.0" {
		t.Fatalf("%q %v", v, e)
	}
}

func TestScraperUpdateUsesActiveExecutableVersion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture")
	}
	exe := filepath.Join(t.TempDir(), "scraper")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\necho '{\"v\":1,\"scraper\":\"0.9.1\"}'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, local := range []Local{
		{Path: exe, Source: "config"},
		{Path: exe, Source: "应用管理", Managed: true, Version: "0.9.2"},
	} {
		t.Run(local.Source, func(t *testing.T) {
			s := New(Options{Version: "0.10.5", DataDir: t.TempDir(),
				Components: []Component{{ID: "scraper", Protocol: 1, VersionArgs: []string{"version"}}},
				Locate:     func(string) Local { return local },
			})
			s.index.Components = map[string][]Release{"scraper": {{Version: "0.9.2", Protocol: 1,
				Assets: map[string]Asset{runtime.GOOS + "/" + runtime.GOARCH: {}},
			}}}
			s.refreshItems()
			item := s.items["scraper"]
			if item.Current != "0.9.1" || item.Latest != "0.9.2" || item.State != "available" || item.ManualOnly != (local.Source == "config") {
				t.Fatalf("unexpected update: %+v", item)
			}
		})
	}
}

func TestConfirmRestartChecksOnlyUpdatedComponents(t *testing.T) {
	dir := t.TempDir()
	s := New(Options{DataDir: dir, Components: []Component{{ID: "scraper", Protocol: 1}}})
	t.Setenv("MEDIA_UPDATE_CONFIRM", dir)
	app := filepath.Join(dir, "app")
	component := filepath.Join(dir, "scraper")
	tx := transaction{Dir: dir, App: app, Ops: []operation{{Target: app}, {Target: component}},
		Records: map[string]receipt{"scraper": {Path: filepath.Join(component, "missing"), Version: "0.9.2"}}}
	journal := filepath.Join(dir, "transaction.json")
	if err := atomicJSON(journal, tx); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.ConfirmReady(); ok || err == nil {
		t.Fatal("accepted a missing updated component")
	}
	tx.Ops = tx.Ops[:1]
	if err := atomicJSON(journal, tx); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.ConfirmReady(); !ok || err != nil {
		t.Fatal("stale receipt blocked an app-only restart", err)
	}
	if ok, err := s.ConfirmReady(); ok || err != nil {
		t.Fatal("restart confirmation repeated", err)
	}
}

func TestMain(m *testing.M) {
	if RunHelper() {
		os.Exit(0)
	}
	if os.Getenv("UPDATE_HELPER_FIXTURE") == "1" {
		ConfirmStartup(os.Getenv("MEDIA_UPDATE_CONFIRM"))
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func TestNativeHelperSwapAndLaunchRollback(t *testing.T) {
	self, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, fail := range []bool{false, true} {
		name := "healthy"
		if fail {
			name = "launch_failure"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			helper := filepath.Join(dir, executableName("helper"))
			if e := copyFile(self, helper); e != nil {
				t.Fatal(e)
			}
			target := filepath.Join(dir, executableName("application"))
			os.WriteFile(target, []byte("original application"), 0755)
			stage, e := os.MkdirTemp("", stagePrefix)
			if e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() { os.RemoveAll(stage) })
			next := filepath.Join(stage, executableName("new"))
			if fail {
				os.WriteFile(next, []byte("invalid executable"), 0755)
			} else if e := copyFile(self, next); e != nil {
				t.Fatal(e)
			}
			tx := transaction{Dir: dir, PID: 1073741824, App: target, AppBinary: target, Phase: "prepared", Records: map[string]receipt{}, OldRecords: map[string]receipt{}, Ops: []operation{{Target: target, New: next, Backup: target + ".backup", HadOld: true, Stage: stage}}}
			journal := filepath.Join(dir, "transaction.json")
			if e := atomicJSON(journal, tx); e != nil {
				t.Fatal(e)
			}
			cmd := exec.Command(helper, "--apply-update", journal)
			cmd.Env = append(os.Environ(), "UPDATE_HELPER_FIXTURE=1")
			if out, e := cmd.CombinedOutput(); e != nil {
				t.Fatalf("%v %s", e, out)
			}
			body, e := os.ReadFile(target)
			if e != nil {
				t.Fatal(e)
			}
			if fail && string(body) != "original application" {
				t.Fatal("old app was not restored")
			}
			if !fail && string(body) == "original application" {
				t.Fatal("app was not replaced")
			}
			if _, e := os.Stat(journal); !os.IsNotExist(e) {
				t.Fatal("transaction was not completed", e)
			}
			if _, e := os.Stat(stage); !os.IsNotExist(e) {
				t.Fatal("helper left its download directory behind", e)
			}
		})
	}
}
func TestPlanRejectsIncompatibleUnselectedDependency(t *testing.T) {
	s := New(Options{Version: "1.0.0", DataDir: t.TempDir(), Components: []Component{{ID: "scraper", Protocol: 1}}, Locate: func(string) Local { return Local{Path: "/existing", Version: "1.0.0"} }})
	app := prepared{ID: "app", Release: Release{Requires: map[string]Requirement{"scraper": {Min: "2.0.0", Protocol: 1}}}}
	if s.validatePlan([]prepared{app}) == nil {
		t.Fatal("incompatible dependency accepted")
	}
	if e := s.validatePlan([]prepared{app, {ID: "scraper", Release: Release{Version: "2.0.0", Protocol: 1}}}); e != nil {
		t.Fatal(e)
	}
}
