package icons_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"floe/internal/files"
	"floe/internal/i18n"
	"floe/internal/icons"
	"floe/internal/testfs"
	"floe/internal/usererr"
)

// packageFiles stand in for the Icon package: what is kept, a service in two categories, sizes and
// folders that are not kept, a resource with only a dark variant, one whose dark variant comes first, and
// macOS's resource forks.
var packageFiles = []string{
	"Architecture-Service-Icons_01022030/Arch_Artificial-Intelligence/48/Arch_Amazon-Bedrock_48.svg",
	"Architecture-Service-Icons_01022030/Arch_Compute/48/Arch_AWS-Lambda_48.svg",
	"Architecture-Service-Icons_01022030/Arch_Compute/32/Arch_AWS-Lambda_32.svg",
	"Architecture-Service-Icons_01022030/Arch_Management-Tools/48/Arch_AWS-Lambda_48.svg",
	"Architecture-Group-Icons_01022030/AWS-Cloud-logo_32.svg",
	"Architecture-Group-Icons_01022030/AWS-Cloud-logo_32_Dark.svg",
	"Architecture-Group-Icons_01022030/Region_32.svg",
	"Resource-Icons_01022030/Res_General-Icons/Res_48_Light/Res_Client_48_Light.svg",
	"Resource-Icons_01022030/Res_General-Icons/Res_48_Dark/Res_Client_48_Dark.svg",
	"Resource-Icons_01022030/Res_General-Icons/Res_48_Dark/Res_Night_48_Dark.svg",
	"Resource-Icons_01022030/Res_General-Icons/Res_48_Dark/Res_Server_48_Dark.svg",
	"Resource-Icons_01022030/Res_General-Icons/Res_48_Light/Res_Server_48_Light.svg",
	"Resource-Icons_01022030/Res_Compute/Res_AWS-Lambda_Lambda-Function_48.svg",
	"Category-Icons_01022030/Arch-Category_Compute_48.svg",
	"__MACOSX/Architecture-Service-Icons_01022030/Arch_Compute/48/._Arch_AWS-Lambda_48.svg",
}

// writeZip writes a zip of files, each an SVG holding its own path, and returns its path.
func writeZip(t *testing.T, name string, files []string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, name := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><title>` + name + "</title></svg>\n")); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

const page = "https://aws.amazon.com/architecture/icons/"

// told is err as the command line tells it.
func told(err error) string {
	return usererr.Tell(i18n.EnglishCatalog(), err).Render("floe: ")
}

func local(path string) icons.Source {
	return icons.Source{Name: filepath.Base(path), At: path}
}

func fetch(t *testing.T, set *icons.Store, from icons.Source, force bool) icons.Fetched {
	t.Helper()
	var sources []icons.Source
	if from.At != "" {
		sources = append(sources, from)
	}
	got, err := set.Fetch(context.Background(), "aws", sources, force)
	if err != nil {
		t.Fatal(told(err))
	}
	return got
}

func TestFetchAndSearch(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	set := icons.New(root, false, "")
	dir := filepath.Join(root, "aws")
	// Before a fetch, a search and a lookup say how to fetch.
	notFetched := "floe: AWS icons are not in " + dir + `; run "floe icons fetch aws" (downloads about 14MB from aws.amazon.com) and try again`
	_, err := set.Search("aws", []string{"lambda"})
	if got := told(err); got != notFetched {
		t.Errorf("Search before a fetch = %s, want %s", got, notFetched)
	}
	_, err = set.Lookup("aws/aws-lambda")
	if got := told(err); got != notFetched {
		t.Errorf("Lookup before a fetch = %s, want %s", got, notFetched)
	}

	zipFile := local(writeZip(t, "Icon-package.zip", packageFiles))
	got := fetch(t, set, zipFile, false)
	if want := (icons.Fetched{Title: "AWS", Dir: dir, Version: "01022030", Count: 8, Already: false}); got != want {
		t.Errorf("Fetch = %+v, want %+v", got, want)
	}
	// The same version again is kept, unless forced.
	if got := fetch(t, set, zipFile, false); !got.Already || got.Version != "01022030" {
		t.Errorf("Fetch of the same version = %+v, want it already there", got)
	}
	if got := fetch(t, set, zipFile, true); got.Already || got.Count != 8 {
		t.Errorf("Fetch --force = %+v, want 8 fetched", got)
	}

	hits, err := set.Search("aws", []string{"LAMBDA"})
	if err != nil {
		t.Fatal(err)
	}
	wantHits := []icons.Hit{{Name: "aws/aws-lambda", Category: "Compute"}, {Name: "aws/res/aws-lambda-lambda-function", Category: "Compute"}}
	if !reflect.DeepEqual(hits, wantHits) {
		t.Errorf("Search lambda = %v, want %v", hits, wantHits)
	}
	if hits, serr := set.Search("aws", []string{"lambda", "function"}); serr != nil || len(hits) != 1 {
		t.Errorf("Search lambda function = %v, %v, want the function only", hits, serr)
	}
	// A name as a spec writes it finds itself.
	if hits, serr := set.Search("aws", []string{"aws/aws-lambda"}); serr != nil || len(hits) != 1 {
		t.Errorf("Search aws/aws-lambda = %v, %v, want aws/aws-lambda", hits, serr)
	}
	_, err = set.Search("aws", []string{"lambda", "nothing"})
	// The way to list every icon says why the set's name is searched for.
	if said := told(err); !strings.Contains(said, `every name begins with "aws/", so floe icons search aws aws`) {
		t.Errorf("Search without a hit = %s, want why floe icons search aws aws lists every one", said)
	}
	if e, ok := errors.AsType[*usererr.Error](err); !ok ||
		!strings.Contains(i18n.New(i18n.Tag("ja")).Msg(e.Key, e.Args...), "名前はどれも「aws/」で始まる") {
		t.Errorf("Search without a hit in Japanese = %v, want why floe icons search aws aws lists every one", err)
	}

	// A service in two categories keeps the first; an icon keeps its light variant, wherever its dark one
	// comes, and a dark variant alone is the icon.
	for name, want := range map[string]string{
		"aws-lambda": "Arch_Compute/48", "res/client": "Res_Client_48_Light", "res/server": "Res_Server_48_Light",
		"group/aws-cloud-logo": "AWS-Cloud-logo_32.svg", "res/night": "Res_Night_48_Dark",
	} {
		b, rerr := lookupSVG(set, "aws/" + name)
		if rerr != nil || !strings.Contains(string(b), want) {
			t.Errorf("Lookup aws/%s = %s, %v, want the one of %s", name, b, rerr, want)
		}
	}
	// Nothing is left beside the icons.
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 {
		t.Errorf("the icons' root holds %v, %v; want aws alone", entries, err)
	}
}

func TestLookup(t *testing.T) { //nolint:tparallel // the subtests check what the steps of the test left
	t.Parallel()

	root := t.TempDir()
	set := icons.New(root, false, "")
	fetch(t, set, local(writeZip(t, "Icon-package.zip", packageFiles)), false)
	// A name its set does not hold, and one outside the set's directory, are not read.
	for _, name := range []string{"aws/amazon-ec2", "aws/../../etc/passwd", "aws/"} {
		if b, err := lookupSVG(set, name); !errors.Is(err, icons.ErrNoIcon) {
			t.Errorf("Lookup %s = %q, %v; want ErrNoIcon", name, b, err)
		}
	}
	// A name needs a known set in front.
	for _, name := range []string{"aws-lambda", "nope/aws-lambda"} {
		if _, err := set.Lookup(name); !errors.Is(err, icons.ErrNoSet) {
			t.Errorf("Lookup %s = %v, want ErrNoSet", name, err)
		}
	}
	// An icon of the index that is gone is told at its file in the system's words, to fetch the set again.
	const again = `; run "floe icons fetch aws --force" to fetch the icons again`
	svg := filepath.Join(root, "aws", "aws-lambda.svg")
	if err := os.Remove(svg); err != nil {
		t.Fatal(err)
	}
	_, gone := set.Lookup("aws/aws-lambda")
	_, _, svgGone := files.Read(svg)
	t.Run("an icon gone", func(t *testing.T) { //nolint:paralleltest // as above
		if told(gone) != svg+": cannot be read ("+testfs.Words(t, svgGone)+")"+again {
			t.Errorf("Lookup of an icon gone = %s", told(gone))
		}
	})
	// One the index or a link leads out of the set's directory is not read, told at the name the index holds.
	outside := filepath.Join(t.TempDir(), "out.svg")
	if err := os.WriteFile(outside, []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 0o600); err != nil {
		t.Fatal(err)
	}
	testfs.Symlink(t, outside, svg)
	if b, err := lookupSVG(set, "aws/aws-lambda"); told(err) != svg+": cannot be read (path escapes from parent)"+again {
		t.Errorf("Lookup of a link out = %q, %s", b, told(err))
	}
	if err := os.Remove(svg); err != nil {
		t.Fatal(err)
	}
	// The index is read once: a lookup after it is gone still finds the icon.
	if err := os.Remove(filepath.Join(root, "aws", "index.json")); err != nil {
		t.Fatal(err)
	}
	if b, err := lookupSVG(set, "aws/res/client"); err != nil || len(b) == 0 {
		t.Errorf("Lookup after the index is gone = %q, %v; want the icon", b, err)
	}
	// The set's directory gone, it is told at it, to fetch the set again.
	if err := os.RemoveAll(filepath.Join(root, "aws")); err != nil {
		t.Fatal(err)
	}
	_, setGone := set.Lookup("aws/res/client")
	_, rootGone := files.OpenRoot(filepath.Join(root, "aws"))
	t.Run("the set's directory gone", func(t *testing.T) { //nolint:paralleltest // as above
		if told(setGone) != filepath.Join(root, "aws")+": cannot be read ("+testfs.Words(t, rootGone)+")"+again {
			t.Errorf("Lookup with the set's directory gone = %s", told(setGone))
		}
	})
}

func TestFetchFromURL(t *testing.T) {
	t.Parallel()

	zipBytes, err := os.ReadFile(writeZip(t, "Icon-package.zip", packageFiles))
	if err != nil {
		t.Fatal(err)
	}
	var gets atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gets.Add(1)
		if r.URL.Path != "/x/Icon-package_01022030.abc.zip" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(zipBytes) //nolint:errcheck // the test reads what arrives
	}))
	t.Cleanup(srv.Close)

	root := t.TempDir()
	set := icons.New(root, false, "")
	url := srv.URL + "/x/Icon-package_01022030.abc.zip"
	if got := fetch(t, set, icons.Source{Name: url, At: url}, false); got.Count != 8 {
		t.Errorf("Fetch from a URL = %+v", got)
	}
	missing := srv.URL + "/missing.zip"
	_, err = set.Fetch(context.Background(), "aws", []icons.Source{{Name: missing, At: missing}}, true)
	if want := missing + ": cannot be downloaded (HTTP 404); check the network, or download the Icon package zip in a browser and run: floe icons fetch aws <path-or-url>"; told(err) != want {
		t.Errorf("Fetch of a missing URL = %s, want %s", told(err), want)
	}
	// The version in the URL is already there, so it is not downloaded again, nor its directory written: a
	// store made read-only after the fetch is no reason to stop.
	if err := os.Chmod(root, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o700) }) //nolint:errcheck // for TempDir to remove it
	before := gets.Load()
	if got := fetch(t, set, icons.Source{Name: url, At: url}, false); !got.Already || gets.Load() != before {
		t.Errorf("Fetch of a URL of the same version = %+v after %d requests, want none", got, gets.Load()-before)
	}
}

// A store that cannot be written to is told before the download, as the store is written.
func TestFetchCannotWrite(t *testing.T) {
	t.Parallel()
	testfs.UnixOnly(t, "chmod keeps a directory from being written")

	var gets atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gets.Add(1)
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	parent := t.TempDir()
	if err := os.Chmod(parent, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) }) //nolint:errcheck // for TempDir to remove it
	root := filepath.Join(parent, "x")
	url := srv.URL + "/x/Icon-package_01022030.abc.zip"
	_, err := icons.New(root, false, "").Fetch(context.Background(), "aws", []icons.Source{{Name: url, At: url}}, false)
	if os.Geteuid() == 0 {
		t.Skip("root writes to any directory")
	}
	want := root + ": cannot be written (permission denied): check that its directory exists and can be written to, " +
		"and that its name is free and not too long"
	if told(err) != want || gets.Load() != 0 {
		t.Errorf("Fetch into a directory that cannot be written = %s after %d requests, want %s before any", told(err), gets.Load(), want)
	}
}

// A root that a setting names, read or written, is told for the setting when it is no directory (a file, or under
// one) or cannot be written in.
func TestSettingTold(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(dir, "locked")
	if err := os.Mkdir(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) }) //nolint:errcheck // for TempDir to remove it
	zip := local(filepath.Join(dir, "icons.zip"))
	want := func(root, why string) string {
		return "floe: FLOE_ICONS_DIR is " + root + ", which cannot be used as a directory (" + why + "); make it a " +
			"directory floe can use, or set FLOE_ICONS_DIR to another directory"
	}
	under := filepath.Join(file, "sub")
	t.Run("no directory to search", func(t *testing.T) {
		testfs.UnixOnly(t, "a path under a file is read as not there on Windows (W12)")
		t.Parallel()
		for _, root := range []string{file, under} {
			if _, err := icons.New(root, false, "FLOE_ICONS_DIR").Search("aws", []string{"x"}); told(err) != want(root, "not a directory") {
				t.Errorf("Search in %s = %s", root, told(err))
			}
		}
	})
	t.Run("no directory to fetch into", func(t *testing.T) {
		t.Parallel()
		// Under a file, what making it says, as the system says it.
		for root, why := range map[string]string{file: "not a directory", under: testfs.Words(t, files.MkdirAll(under, 0o700))} {
			if _, err := icons.New(root, false, "FLOE_ICONS_DIR").Fetch(context.Background(), "aws", []icons.Source{zip}, false); told(err) != want(root, why) {
				t.Errorf("Fetch into %s = %s", root, told(err))
			}
		}
	})
	t.Run("cannot be written in", func(t *testing.T) {
		t.Parallel()
		testfs.UnixOnly(t, "chmod keeps a directory from being written")
		_, err := icons.New(locked, false, "FLOE_ICONS_DIR").Fetch(context.Background(), "aws", []icons.Source{zip}, false)
		if os.Geteuid() == 0 {
			t.Skip("root writes to any directory")
		}
		if told(err) != want(locked, "permission denied") {
			t.Errorf("Fetch into %s = %s", locked, told(err))
		}
	})
}

// badZips are a zip whose directory claims one record more than it holds (truncated), and one whose stored
// entry does not match its CRC (checksum).
func badZips(t *testing.T) (truncated, checksum string) {
	t.Helper()
	b, err := os.ReadFile(writeZip(t, "Icon-package.zip", packageFiles[:2]))
	if err != nil {
		t.Fatal(err)
	}
	// The end of central directory record, without a comment, is the last 22 bytes; its counts at 8 and 10.
	end := len(b) - 22
	binary.LittleEndian.PutUint16(b[end+8:], 3)
	binary.LittleEndian.PutUint16(b[end+10:], 3)
	truncated = filepath.Join(t.TempDir(), "cut.zip")
	if err = os.WriteFile(truncated, b, 0o600); err != nil { //nolint:gosec // G703: the test's own temporary file
		t.Fatal(err)
	}
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, err := zw.CreateHeader(&zip.FileHeader{Name: packageFiles[0], Method: zip.Store}) //nolint:exhaustruct // a test's entry
	if err == nil {
		_, err = w.Write([]byte("<svg/>"))
	}
	if err == nil {
		err = zw.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	stored := zb.Bytes()
	// The stored data follows the 30-byte local header and the name: a changed byte breaks its CRC.
	stored[30+len(packageFiles[0])] ^= 0xff
	checksum = filepath.Join(t.TempDir(), "crc.zip")
	if err = os.WriteFile(checksum, stored, 0o600); err != nil {
		t.Fatal(err)
	}
	return truncated, checksum
}

func TestFetchRefusals(t *testing.T) { //nolint:tparallel // the refusals are done before what is left is checked
	t.Parallel()

	root := t.TempDir()
	set := icons.New(root, false, "")
	dir := filepath.Join(root, "aws")
	notZip := filepath.Join(t.TempDir(), "page.html")
	if err := os.WriteFile(notZip, []byte("<html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	empty := writeZip(t, "empty.zip", []string{"README.txt"})
	missing := filepath.Join(t.TempDir(), "none.zip")
	_, _, missingErr := files.Read(missing)
	folder := t.TempDir()
	truncated, checksum := badZips(t)
	for _, c := range []struct {
		from icons.Source
		want string
	}{
		{local(notZip), "page.html: is not a zip file; pass the Icon package zip from " + page + ": floe icons fetch aws <path-or-url>"},
		{local(empty), "empty.zip: holds no AWS icons; pass the Icon package zip from " + page + ": floe icons fetch aws <path-or-url>"},
		{local(missing), "none.zip: " + testfs.Words(t, missingErr)},
		{icons.Source{Name: "dir", At: folder}, "dir: is a directory"},
		{local(checksum), "crc.zip: cannot be read as a zip (zip: checksum error); download it again"},
		{local(truncated), "cut.zip: cannot be read as a zip (unexpected EOF); download it again"},
		{local(lying(t)), "lie.zip: cannot be read as a zip (zip: not a valid zip file); download it again"},
	} {
		t.Run(c.from.Name, func(t *testing.T) { //nolint:paralleltest // as above
			if _, err := set.Fetch(context.Background(), "aws", []icons.Source{c.from}, false); told(err) != c.want {
				t.Errorf("Fetch %s = %s, want %s", c.from.Name, told(err), c.want)
			}
		})
	}
	// Refusals leave nothing behind.
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Errorf("after refusals the icons' root holds %v, %v", entries, err)
	}

	// A broken index is refused by a search and a fetch, at its place, and replaced by a fetch --force.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	index := filepath.Join(dir, "index.json")
	if err := os.WriteFile(index, []byte("{\n  \"version\": 1}"), 0o600); err != nil {
		t.Fatal(err)
	}
	zipFile := local(writeZip(t, "Icon-package.zip", packageFiles))
	want := index + `:2:14: cannot be read (json: cannot unmarshal number into Go struct field index.version of type string); ` +
		`run "floe icons fetch aws --force" to fetch the icons again`
	_, serr := set.Search("aws", []string{"lambda"})
	_, ferr := set.Fetch(context.Background(), "aws", []icons.Source{zipFile}, false)
	//nolint:paralleltest // paralleltest places here the subtests of the refusals above, done before what is left is checked
	for _, err := range []error{serr, ferr} {
		if told(err) != want {
			t.Errorf("a broken index = %s, want %s", told(err), want)
		}
	}
	if got := fetch(t, set, zipFile, true); got.Count != 8 {
		t.Errorf("Fetch --force over a broken index = %+v", got)
	}

	// A set floe cannot fetch is refused by name, and is not a name without a set.
	_, err := set.Fetch(context.Background(), "nope", nil, false)
	if want := `floe: unknown icon set "nope"; use aws, gcp, azure, simple-icons`; told(err) != want || errors.Is(err, icons.ErrNoSet) {
		t.Errorf("Fetch nope = %s, want %s", told(err), want)
	}
}

// lying is a zip whose entry holds more than it says.
func lying(t *testing.T) string {
	t.Helper()
	data := []byte("<svg/>")
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, err := zw.CreateRaw(&zip.FileHeader{ //nolint:exhaustruct // a test's entry
		Name: packageFiles[0], Method: zip.Store, CRC32: crc32.ChecksumIEEE(data),
		CompressedSize64: 6, UncompressedSize64: 5, // len(data), and one less
	})
	if err == nil {
		_, err = w.Write(data)
	}
	if err == nil {
		err = zw.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "lie.zip")
	if err := os.WriteFile(path, zb.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// An index that is no JSON is told at the place encoding/json names, and one that cannot be read in the
// system's words, as fetching again would not mend it.
func TestBrokenIndex(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		index, want string
	}{
		{"{", `:1:1: cannot be read (unexpected end of JSON input); run "floe icons fetch aws --force" to fetch the icons again`},
		{`{"icons": "日"}`, `:1:13: cannot be read (json: cannot unmarshal string into Go struct field index.icons of type map[string]icons.entry); ` +
			`run "floe icons fetch aws --force" to fetch the icons again`},
		{`{}`, `: holds no version of the icons; run "floe icons fetch aws --force" to fetch them again`},
		{`null`, `: holds no version of the icons; run "floe icons fetch aws --force" to fetch them again`},
	} {
		dir := filepath.Join(t.TempDir(), "aws")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		index := filepath.Join(dir, "index.json")
		if err := os.WriteFile(index, []byte(c.index), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := icons.New(filepath.Dir(dir), false, "").Search("aws", []string{"x"}); told(err) != index+c.want {
			t.Errorf("index %s = %s, want %s", c.index, told(err), index+c.want)
		}
	}
	t.Run("FIFO", func(t *testing.T) {
		t.Parallel()
		// An index that is a FIFO is told to fetch the set again, unopened.
		fifoRoot := t.TempDir()
		if err := os.Mkdir(filepath.Join(fifoRoot, "aws"), 0o700); err != nil {
			t.Fatal(err)
		}
		testfs.Mkfifo(t, filepath.Join(fifoRoot, "aws", "index.json"))
		if _, err := icons.New(fifoRoot, false, "").Search("aws", []string{"x"}); told(err) != filepath.Join(fifoRoot, "aws", "index.json")+
			`: is neither a regular file nor a directory (a FIFO, a device or the like), which floe does not open; run "floe icons fetch aws --force" to fetch the icons again` {
			t.Errorf("an index that is a FIFO = %s", told(err))
		}
	})
	t.Run("under a file", func(t *testing.T) {
		testfs.UnixOnly(t, "a path under a file is read as not there on Windows (W12)")
		t.Parallel()
		// The set's directory a file, in a store that is one, a fetch mends.
		fileSet := t.TempDir()
		if err := os.WriteFile(filepath.Join(fileSet, "aws"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := icons.New(fileSet, false, "").Search("aws", []string{"x"}); told(err) != filepath.Join(fileSet, "aws", "index.json")+
			`: cannot be read (not a directory); run "floe icons fetch aws --force" to fetch the icons again` {
			t.Errorf("a set's directory that is a file = %s", told(err))
		}
		// A root that is a file: what is under it is no directory, told as it is (a fetch cannot mend it).
		file := filepath.Join(t.TempDir(), "f")
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := icons.New(file, false, "").Search("aws", []string{"x"}); told(err) != file+"/aws/index.json: not a directory" {
			t.Errorf("a root that is a file = %s", told(err))
		}
		// A store under a file is told as it is (the default one is none, which cli tells), and a fetch into one
		// stops before the network (the context is done).
		under := filepath.Join(file, "x")
		if _, err := icons.New(under, false, "").Search("aws", []string{"x"}); told(err) != under+"/aws/index.json: not a directory" {
			t.Errorf("a root under a file = %s", told(err))
		}
		done, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := icons.New(under, false, "").Fetch(done, "aws", nil, false); !strings.HasPrefix(told(err), under+": cannot be written (not a directory): check") {
			t.Errorf("a fetch into a root under a file = %s", told(err))
		}
	})
	t.Run("a fetch into a file", func(t *testing.T) {
		t.Parallel()
		file := filepath.Join(t.TempDir(), "f")
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := icons.New(file, false, "").Fetch(context.Background(), "aws", []icons.Source{local(writeZip(t, "Icon-package.zip", packageFiles))}, true)
		if want := file + ": cannot be written (not a directory): check"; !strings.HasPrefix(told(err), want) {
			t.Errorf("a fetch --force into a root that is a file = %s, want %s…", told(err), want)
		}
	})
	// A fetch failing at the network (the context is done) makes nothing.
	done, cancel := context.WithCancel(context.Background())
	cancel()
	typo := filepath.Join(t.TempDir(), "typo")
	if _, err := icons.New(typo, false, "").Fetch(done, "aws", nil, false); err == nil {
		t.Error("a fetch with its context done went on")
	}
	if _, err := os.Stat(typo); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a fetch failing at the network left %s: %v", typo, err)
	}
}

// A name of the index that leads out of the set's directory by .. is not read, told at the name it holds.
func TestLookupStaysInside(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	dir := filepath.Join(root, "aws")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for file, text := range map[string]string{
		filepath.Join(root, "out.svg"):   `<svg xmlns="http://www.w3.org/2000/svg"/>`,
		filepath.Join(dir, "in.svg"):     `<svg xmlns="http://www.w3.org/2000/svg" id="in"/>`,
		filepath.Join(dir, "index.json"): `{"version": "1", "icons": {"../out": {}, "link": {}, "abs": {}, "fifo": {}, "locked": {}}}`,
	} {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	set := icons.New(root, false, "")
	const again = `; run "floe icons fetch aws --force" to fetch the icons again`
	// The name of the index is joined to the set's directory as it is written.
	want := dir + string(filepath.Separator) + "../out.svg: cannot be read (path escapes from parent)" + again
	if b, err := lookupSVG(set, "aws/../out"); told(err) != want {
		t.Errorf("Lookup of ../out = %q, %s", b, told(err))
	}
	// A link that stays in the set is read; one to a file of the set by its absolute path is not (LIMIT: in
	// Lookup).
	for link, to := range map[string]string{"link.svg": "in.svg", "abs.svg": filepath.Join(dir, "in.svg")} {
		testfs.Symlink(t, to, filepath.Join(dir, link))
	}
	if b, err := lookupSVG(set, "aws/link"); err != nil || !strings.Contains(string(b), `id="in"`) {
		t.Errorf("Lookup of a link inside = %q, %v", b, err)
	}
	if b, err := lookupSVG(set, "aws/abs"); told(err) != filepath.Join(dir, "abs.svg")+": cannot be read (path escapes from parent)"+again {
		t.Errorf("Lookup of abs = %q, %s", b, told(err))
	}
	t.Run("FIFO", func(t *testing.T) {
		t.Parallel()
		// Nor is a FIFO, unopened.
		testfs.Mkfifo(t, filepath.Join(dir, "fifo.svg"))
		want := filepath.Join(dir, "fifo.svg") + ": is neither a regular file nor a directory (a FIFO, a device or the like), " +
			"which floe does not open" + again
		if b, err := lookupSVG(set, "aws/fifo"); told(err) != want {
			t.Errorf("Lookup of fifo = %q, %s; want %s", b, told(err), want)
		}
	})
	t.Run("not to be read", func(t *testing.T) {
		t.Parallel()
		testfs.UnixOnly(t, "chmod keeps a file from being read")
		// What the system does not let floe read a fetch cannot mend: it is told as it is.
		locked := filepath.Join(dir, "locked.svg")
		if err := os.WriteFile(locked, nil, 0o000); err != nil {
			t.Fatal(err)
		}
		if os.Getuid() != 0 {
			if _, err := set.Lookup("aws/locked"); told(err) != locked+": permission denied" {
				t.Errorf("Lookup of a file not to be read = %s", told(err))
			}
		}
	})
}

// A set not fetched is told once, for goroutines looking up in one store at once too.
func TestNotFetchedOnce(t *testing.T) {
	t.Parallel()

	s := icons.New(t.TempDir(), false, "")
	errs := make([]error, 8)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { _, errs[i] = s.Lookup("aws/aws-lambda") })
	}
	wg.Wait()
	r := usererr.Tell(i18n.EnglishCatalog(), usererr.Collect(errs...))
	if len(r.Mistakes) != 1 || !strings.Contains(r.Mistakes[0].Text, "not in") {
		t.Fatalf("a set not fetched looked up at once = %q, want it told once", r.Render(""))
	}
}

// The set built in is read without a directory for icons, or with one that cannot be: its icons, found by name or
// short name, are lines (Mono). A set to fetch is told why there is no directory.
func TestBuiltin(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	noDir := usererr.New("dir_relative", "FLOE_ICONS_DIR", "rel")
	for what, s := range map[string]*icons.Store{
		"Without(nil)":        icons.Without(nil),
		"Without(err)":        icons.Without(noDir),
		"a root not there":    icons.New(filepath.Join(t.TempDir(), "none"), false, ""),
		"a root under a file": icons.New(filepath.Join(file, "icons"), true, ""),
	} {
		b, err := lookupSVG(s, "lucide/users")
		if err != nil || !bytes.Contains(b, []byte(`stroke="currentColor"`)) {
			t.Errorf("%s: Lookup lucide/users = %.40q, %v", what, b, err)
		}
		for _, name := range []string{"lucide/nope", "lucide/../lucide/users", "lucide/"} {
			if _, lookErr := s.Lookup(name); !errors.Is(lookErr, icons.ErrNoIcon) {
				t.Errorf("%s: Lookup %s = %v, want ErrNoIcon", what, name, lookErr)
			}
		}
		// The icon the word names whole comes first, before those it is part of.
		hits, err := s.Search("lucide", []string{"user"})
		if err != nil || len(hits) < 2 || hits[0] != (icons.Hit{Name: "lucide/user", Category: "account"}) ||
			!slices.Contains(hits, icons.Hit{Name: "lucide/users", Category: "account"}) {
			t.Errorf("%s: Search lucide user = %v, %v; want lucide/user first, and lucide/users", what, hits, err)
		}
		if hits, err := s.Search("lucide", []string{"db"}); err != nil || len(hits) == 0 || hits[0].Name != "lucide/database" {
			t.Errorf("%s: Search lucide db = %v, %v; want lucide/database first", what, hits, err)
		}
	}
	if _, err := icons.Without(noDir).Lookup("aws/aws-lambda"); !errors.Is(err, noDir) {
		t.Errorf("Without(err): Lookup aws/aws-lambda = %v, want %v", err, noDir)
	}
	// What draws gives the icons it has: nil is a test's, whose set to fetch is floe's failure.
	if _, err := icons.Without(nil).Lookup("aws/aws-lambda"); err == nil || errors.As(err, new(*usererr.Error)) {
		t.Errorf("Without(nil): Lookup aws/aws-lambda = %v, want floe's failure", err)
	}
	for name, want := range map[string]bool{"lucide/users": true, "lucide/nope": true, "simple-icons/github": true, "aws/aws-lambda": false, "users": false, "nope/x": false} {
		if icons.Mono(name) != want {
			t.Errorf("Mono(%s) = %t, want %t", name, !want, want)
		}
	}
}

// The set built in is never fetched: told so before anything is done, and a set floe does not know is told the
// sets it fetches, not the one built in.
func TestFetchBuiltin(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "icons")
	s := icons.New(root, false, "")
	_, err := s.Fetch(context.Background(), "lucide", nil, false)
	var e *usererr.Error
	if !errors.As(err, &e) || e.Key != "icons_builtin" {
		t.Errorf("Fetch lucide = %v, want icons_builtin", err)
	}
	if _, err := os.Stat(root); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Fetch lucide made %s (%v)", root, err)
	}
	if err := icons.CheckFetch("nope", 0); !errors.As(err, &e) || e.Key != "icons_unknown_set" || strings.Contains(told(err), "lucide") {
		t.Errorf("CheckFetch nope = %v, want icons_unknown_set without lucide", err)
	}
}

// lookupSVG is the SVG of the icon of name in s.
func lookupSVG(s *icons.Store, name string) ([]byte, error) {
	icon, err := s.Lookup(name)
	return icon.SVG, err
}
