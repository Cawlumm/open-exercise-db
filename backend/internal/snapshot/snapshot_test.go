package snapshot

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	idA  = "00000000-0000-4000-8000-00000000000a"
	idB  = "00000000-0000-4000-8000-00000000000b"
	imgA = "10000000-0000-4000-8000-00000000000a"
	imgB = "10000000-0000-4000-8000-00000000000b"
)

const taxonomyJSON = `{
  "locales": ["en", "es"],
  "muscle_group": [{"slug": "chest", "label": "Chest"}, {"slug": "triceps", "label": "Triceps"}],
  "equipment": [{"slug": "barbell", "label": "Barbell"}],
  "category": [{"slug": "strength", "label": "Strength"}],
  "mechanic": [{"slug": "compound", "label": "Compound"}],
  "force": [{"slug": "push", "label": "Push"}],
  "level": [{"slug": "beginner", "label": "Beginner"}]
}`

func exerciseJSON(id, slug, img string) string {
	return `{
  "id": "` + id + `",
  "slug": "` + slug + `",
  "created_at": "2026-08-15T19:16:06.960184Z",
  "updated_at": "2026-08-15T19:16:06.960184Z",
  "muscle_group": "chest",
  "secondary_muscles": ["triceps"],
  "category": "strength",
  "equipment": "barbell",
  "mechanic": "compound",
  "license": "Unlicense",
  "images": [{"id": "` + img + `", "license": "Unlicense"}],
  "translations": {
    "en": {"name": "Bench ` + slug + `", "aliases": [], "instructions": ["Lie down.", "Press & hold <up>."]},
    "es": {"name": "Press ` + slug + `", "name_machine_origin": true}
  }
}`
}

func pngBytes(t *testing.T, w, h int, c uint8) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.Gray{Y: c})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

type repo struct {
	t    *testing.T
	root string
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	r := &repo{t: t, root: t.TempDir()}
	r.write("taxonomy.json", []byte(taxonomyJSON))
	r.write("exercises/bench-a.json", []byte(exerciseJSON(idA, "bench-a", imgA)))
	r.write("exercises/bench-b.json", []byte(exerciseJSON(idB, "bench-b", imgB)))
	r.write("images/"+imgA+".png", pngBytes(t, 4, 3, 1))
	r.write("images/"+imgB+".png", pngBytes(t, 2, 5, 2))
	return r
}

func (r *repo) write(rel string, b []byte) {
	r.t.Helper()
	p := filepath.Join(r.root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *repo) load() *Data {
	r.t.Helper()
	d, err := Load(r.root)
	if err != nil {
		r.t.Fatalf("Load: %v", err)
	}
	return d
}

func readJSON(t *testing.T, p string, v any) {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

type page struct {
	Exercises []Exercise `json:"exercises"`
	Total     int        `json:"total"`
}

func build(t *testing.T, d *Data, out string, now time.Time) *Result {
	t.Helper()
	res, err := Build(&Config{Data: d, Out: out, Now: func() time.Time { return now }})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return res
}

var t0 = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func TestBuildPublishesCatalog(t *testing.T) {
	r := newRepo(t)
	out := t.TempDir()
	res := build(t, r.load(), out, t0)
	if !res.Changed || res.NewImages != 2 {
		t.Fatalf("res = %+v", res)
	}
	var m Manifest
	readJSON(t, filepath.Join(out, manifestRelPath), &m)
	if m.Source != DefaultSource || m.GeneratedAt != "2026-12-01T12:00:00Z" || len(m.Locales) != 2 || m.Locales[0].Code != "en" {
		t.Fatalf("manifest = %+v", m)
	}
	var en, es page
	readJSON(t, filepath.Join(out, "v1", m.Locales[0].File), &en)
	readJSON(t, filepath.Join(out, "v1", m.Locales[1].File), &es)
	if en.Total != 2 || en.Exercises[0].ID != idA || en.Exercises[1].ID != idB {
		t.Fatalf("en = %+v", en)
	}
	e := en.Exercises[0]
	wantURL := DefaultImageBase + "/" + imgA + ".png"
	if e.Status != "published" || len(e.Images) != 1 || e.Images[0].URL != wantURL || *e.Images[0].Width != 4 || *e.Images[0].Height != 3 ||
		e.Images[0].ContentType != "image/png" || e.Images[0].Variants[0].URL != wantURL || e.VideoIDs == nil {
		t.Fatalf("en item = %+v", e)
	}
	if e.Translation.RequestedLocale != "en" || e.Translation.Instructions[1] != "Press & hold <up>." || e.Translation.Aliases == nil {
		t.Fatalf("en translation = %+v", e.Translation)
	}
	s := es.Exercises[0].Translation
	if s.RequestedLocale != "es" || s.Name != "Press bench-a" || s.NameLocale != "es" || !s.NameMachineOrigin ||
		s.InstructionsLocale != "en" || s.Instructions[0] != "Lie down." || s.AliasesLocale != "en" {
		t.Fatalf("es translation = %+v", s)
	}
	raw, _ := os.ReadFile(filepath.Join(out, "v1", m.Locales[0].File))
	if bytes.Contains(raw, []byte("\\u0026")) {
		t.Fatalf("HTML-escaped output; the API served & literally: %s", raw)
	}
	img, err := os.ReadFile(filepath.Join(out, imagesRelDir, imgA+".png"))
	if err != nil || !bytes.Equal(img, pngBytes(t, 4, 3, 1)) {
		t.Fatalf("published image: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, taxonomyRelPath)); err != nil {
		t.Fatal(err)
	}
}

func TestBuildIsDeterministicAndHeartbeats(t *testing.T) {
	r := newRepo(t)
	out := t.TempDir()
	build(t, r.load(), out, t0)
	before, _ := os.ReadFile(filepath.Join(out, manifestRelPath))

	if res := build(t, r.load(), out, t0.Add(5*time.Hour)); res.Changed {
		t.Fatal("unchanged data within hours rewrote the manifest")
	}
	after, _ := os.ReadFile(filepath.Join(out, manifestRelPath))
	if !bytes.Equal(before, after) {
		t.Fatal("manifest bytes changed")
	}

	res := build(t, r.load(), out, t0.Add(23*time.Hour))
	if !res.Changed || res.GeneratedAt != "2026-12-01T12:00:00Z" || res.PublishedAt != "2026-12-02T11:00:00Z" {
		t.Fatalf("heartbeat res = %+v", res)
	}
}

func TestRevisionIDFollowsContent(t *testing.T) {
	d := newRepo(t).load()
	a := RevisionID(d.Exercises[0])
	if a != RevisionID(d.Exercises[0]) || len(a) != 36 || !uuidRe.MatchString(a) {
		t.Fatalf("revision %q", a)
	}
	ex := d.Exercises[0]
	ex.Equipment = "barbell2"
	if RevisionID(ex) == a {
		t.Fatal("revision did not change with content")
	}
}

func TestEditChangesGeneratedAt(t *testing.T) {
	r := newRepo(t)
	out := t.TempDir()
	build(t, r.load(), out, t0)
	r.write("exercises/bench-a.json", []byte(strings.Replace(exerciseJSON(idA, "bench-a", imgA), "Lie down.", "Lie flat.", 1)))
	res := build(t, r.load(), out, t0.Add(time.Hour))
	if !res.Changed || res.GeneratedAt != "2026-12-01T13:00:00Z" {
		t.Fatalf("res = %+v", res)
	}
}

func TestShrinkGuard(t *testing.T) {
	r := newRepo(t)
	out := t.TempDir()
	build(t, r.load(), out, t0)
	// Pretend 10 were published, so 2 is under half.
	var m Manifest
	readJSON(t, filepath.Join(out, manifestRelPath), &m)
	m.Locales[0].Total = 10
	b, _ := json.Marshal(m)
	os.WriteFile(filepath.Join(out, manifestRelPath), b, 0o644)

	_, err := Build(&Config{Data: r.load(), Out: out, Now: func() time.Time { return t0 }})
	if err == nil || !strings.Contains(err.Error(), "less than half") {
		t.Fatalf("err = %v", err)
	}
	if _, err := Build(&Config{Data: r.load(), Out: out, ConfirmRemovals: true, Now: func() time.Time { return t0 }}); err != nil {
		t.Fatal(err)
	}
}

func TestDroppedLocaleRefused(t *testing.T) {
	r := newRepo(t)
	out := t.TempDir()
	build(t, r.load(), out, t0)
	r.write("taxonomy.json", []byte(strings.Replace(taxonomyJSON, `["en", "es"]`, `["en"]`, 1)))
	for _, x := range []struct{ id, slug, img string }{{idA, "bench-a", imgA}, {idB, "bench-b", imgB}} {
		s := exerciseJSON(x.id, x.slug, x.img)
		s = strings.Replace(s, `,
    "es": {"name": "Press `+x.slug+`", "name_machine_origin": true}`, "", 1)
		r.write("exercises/"+x.slug+".json", []byte(s))
	}
	_, err := Build(&Config{Data: r.load(), Out: out, Now: func() time.Time { return t0 }})
	if err == nil || !strings.Contains(err.Error(), "locale es") {
		t.Fatalf("err = %v", err)
	}
}

func TestPublishedImageIsImmutable(t *testing.T) {
	r := newRepo(t)
	out := t.TempDir()
	build(t, r.load(), out, t0)
	r.write("images/"+imgA+".png", pngBytes(t, 4, 3, 9))
	_, err := Build(&Config{Data: r.load(), Out: out, Now: func() time.Time { return t0 }})
	if err == nil || !strings.Contains(err.Error(), "needs a new id") {
		t.Fatalf("err = %v", err)
	}
}

func TestRemovedImageStaysPublished(t *testing.T) {
	r := newRepo(t)
	out := t.TempDir()
	build(t, r.load(), out, t0)
	os.Remove(filepath.Join(r.root, "exercises", "bench-b.json"))
	os.Remove(filepath.Join(r.root, "images", imgB+".png"))
	build(t, r.load(), out, t0)
	if _, err := os.Stat(filepath.Join(out, imagesRelDir, imgB+".png")); err != nil {
		t.Fatal("a removed image was unpublished; installed clients may hold its URL")
	}
}

func TestLoadRejects(t *testing.T) {
	cases := []struct {
		name string
		edit func(r *repo)
		want string
	}{
		{"unknown field", func(r *repo) {
			r.write("exercises/bench-a.json", []byte(strings.Replace(exerciseJSON(idA, "bench-a", imgA), `"license"`, `"licence"`, 1)))
		}, "unknown field"},
		{"slug mismatch", func(r *repo) {
			r.write("exercises/bench-c.json", []byte(exerciseJSON("00000000-0000-4000-8000-00000000000c", "bench-a", imgA)))
		}, "match the file name"},
		{"duplicate id", func(r *repo) {
			r.write("exercises/bench-b.json", []byte(exerciseJSON(idA, "bench-b", imgB)))
		}, "is also used by"},
		{"bad uuid", func(r *repo) {
			r.write("exercises/bench-a.json", []byte(exerciseJSON("not-a-uuid", "bench-a", imgA)))
		}, "not a lowercase UUID"},
		{"bad taxonomy", func(r *repo) {
			r.write("exercises/bench-a.json", []byte(strings.Replace(exerciseJSON(idA, "bench-a", imgA), `"equipment": "barbell"`, `"equipment": "spoon"`, 1)))
		}, `equipment "spoon"`},
		{"bad secondary", func(r *repo) {
			r.write("exercises/bench-a.json", []byte(strings.Replace(exerciseJSON(idA, "bench-a", imgA), `["triceps"]`, `["toes"]`, 1)))
		}, `muscle_group "toes"`},
		{"missing image file", func(r *repo) {
			os.Remove(filepath.Join(r.root, "images", imgA+".png"))
		}, "has no file under images/"},
		{"orphan image", func(r *repo) {
			r.write("images/20000000-0000-4000-8000-00000000000a.png", pngBytes(r.t, 1, 1, 0))
		}, "not used by any exercise"},
		{"shared image", func(r *repo) {
			r.write("exercises/bench-b.json", []byte(exerciseJSON(idB, "bench-b", imgA)))
			os.Remove(filepath.Join(r.root, "images", imgB+".png"))
		}, "is also used by bench-a.json"},
		{"corrupt image", func(r *repo) {
			r.write("images/"+imgA+".png", pngBytes(r.t, 4, 3, 1)[:40])
		}, "not a readable image"},
		{"wrong extension", func(r *repo) {
			os.Remove(filepath.Join(r.root, "images", imgA+".png"))
			r.write("images/"+imgA+".jpg", pngBytes(r.t, 4, 3, 1))
		}, "extension says"},
		{"no english name", func(r *repo) {
			r.write("exercises/bench-a.json", []byte(strings.Replace(exerciseJSON(idA, "bench-a", imgA), `"name": "Bench bench-a", `, "", 1)))
		}, "translations.en needs"},
		{"unknown locale", func(r *repo) {
			r.write("exercises/bench-a.json", []byte(strings.Replace(exerciseJSON(idA, "bench-a", imgA), `"es": {`, `"fr": {`, 1)))
		}, `locale "fr"`},
		{"bad time", func(r *repo) {
			r.write("exercises/bench-a.json", []byte(strings.Replace(exerciseJSON(idA, "bench-a", imgA), `"created_at": "2026-08-15T19:16:06.960184Z"`, `"created_at": "yesterday"`, 1)))
		}, "created_at"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			c.edit(r)
			_, err := Load(r.root)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want %q", err, c.want)
			}
		})
	}
}
