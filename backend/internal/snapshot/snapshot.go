// Package snapshot validates the catalog data files in this repository and
// builds the static catalog published on the catalog branch (GitHub Pages).
//
// The repository is the source of truth: exercises/*.json, images/ and
// taxonomy.json. Output is deterministic: an unchanged catalog yields
// byte-identical files and no new manifest.
package snapshot

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// heartbeatAfter is how stale published_at may get before the manifest is
// rewritten with a fresh one. Lyftr v1.0.0-beta.10 and beta.11 refuse a
// manifest whose published_at is over 48 h old, so the daily scheduled run
// keeps those installs syncing. It is well under a day so that every daily run
// refreshes it even when GitHub starts the schedule early or late (24 h would
// let a run at 23h59m skip, leaving ~48 h until the next). Drop it once those
// versions are unsupported.
const heartbeatAfter = 6 * time.Hour

const (
	SchemaVersion = 1
	// DefaultSource names the catalog's origin in the manifest. Consumers key
	// their catalog identity on it.
	DefaultSource = "https://github.com/Cawlumm/open-exercise-db"
	// DefaultImageBase is where the published images live. Absolute, so a
	// consumer needs no knowledge of the host it read the manifest from.
	DefaultImageBase  = "https://cawlumm.github.io/open-exercise-db/v1/images"
	manifestRelPath   = "v1/manifest.json"
	imagesRelDir      = "v1/images"
	taxonomyRelPath   = "v1/taxonomy.json"
	shrinkNumerator   = 1
	shrinkDenominator = 2
)

// Locale is one manifest entry.
type Locale struct {
	Code   string `json:"code"`
	File   string `json:"file"`
	Total  int    `json:"total"`
	SHA256 string `json:"sha256"`
}

// Manifest is v1/manifest.json.
type Manifest struct {
	SchemaVersion int      `json:"schema_version"`
	GeneratedAt   string   `json:"generated_at"`
	PublishedAt   string   `json:"published_at"`
	Source        string   `json:"source"`
	Locales       []Locale `json:"locales"`
}

// Config drives Build.
type Config struct {
	Data            *Data
	Out             string
	Source          string // manifest source; DefaultSource if empty
	ImageBase       string // prefix of published image URLs; DefaultImageBase if empty
	ConfirmRemovals bool
	Now             func() time.Time
	Log             io.Writer
}

// Result reports what Build did.
type Result struct {
	Changed     bool
	GeneratedAt string
	PublishedAt string
	Locales     []Locale
	Bytes       map[string]int
	NewImages   int
}

type collection struct {
	code  string
	items [][]byte
}

// Build renders the catalog and writes any changes under Out.
func Build(cfg *Config) (*Result, error) {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Log == nil {
		cfg.Log = io.Discard
	}
	if cfg.Source == "" {
		cfg.Source = DefaultSource
	}
	if cfg.ImageBase == "" {
		cfg.ImageBase = DefaultImageBase
	}
	cfg.ImageBase = strings.TrimRight(cfg.ImageBase, "/")

	old, err := readManifest(cfg.Out)
	if err != nil {
		return nil, fmt.Errorf("existing manifest is unreadable, refusing to skip the shrink guard: %w", err)
	}

	cols, err := Render(cfg.Data, cfg.ImageBase)
	if err != nil {
		return nil, err
	}
	if err := checkShrink(cfg, old, cols); err != nil {
		return nil, err
	}
	// Checked before anything is written: a published image URL must never
	// start serving different bytes.
	newImages, err := checkImages(cfg)
	if err != nil {
		return nil, err
	}

	res := &Result{Bytes: map[string]int{}, NewImages: len(newImages)}
	files := map[string][]byte{}
	for _, c := range cols {
		body := encode(c.items)
		sum := sha256.Sum256(body)
		hexSum := hex.EncodeToString(sum[:])
		name := fmt.Sprintf("exercises.%s.%s.json", c.code, hexSum[:16])
		files[name] = body
		res.Bytes[name] = len(body)
		res.Locales = append(res.Locales, Locale{Code: c.code, File: name, Total: len(c.items), SHA256: hexSum})
	}
	tb, err := json.MarshalIndent(cfg.Data.Taxonomy, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode taxonomy: %w", err)
	}
	tb = append(tb, '\n')

	dir := filepath.Join(cfg.Out, "v1")
	if err := os.MkdirAll(filepath.Join(cfg.Out, imagesRelDir), 0o755); err != nil {
		return nil, fmt.Errorf("create %s: %w", dir, err)
	}
	if err := writeAtomic(filepath.Join(cfg.Out, ".nojekyll"), nil); err != nil {
		return nil, err
	}
	for _, img := range newImages {
		b, err := os.ReadFile(img.Path)
		if err != nil {
			return nil, err
		}
		if err := writeAtomic(filepath.Join(cfg.Out, imagesRelDir, img.Name), b); err != nil {
			return nil, err
		}
	}
	if err := writeIfChanged(filepath.Join(cfg.Out, taxonomyRelPath), tb); err != nil {
		return nil, err
	}

	now := cfg.Now().UTC()
	res.GeneratedAt = now.Format(time.RFC3339)
	res.PublishedAt = res.GeneratedAt
	if old != nil && old.Source == cfg.Source && sameShas(old.Locales, res.Locales) {
		res.GeneratedAt = old.GeneratedAt
		res.Locales = old.Locales
		pub, perr := time.Parse(time.RFC3339, old.PublishedAt)
		if perr == nil && now.Sub(pub) <= heartbeatAfter {
			res.PublishedAt = old.PublishedAt
			return res, nil
		}
		files = nil // data files already published
	}
	res.Changed = true
	m := Manifest{SchemaVersion: SchemaVersion, GeneratedAt: res.GeneratedAt, PublishedAt: res.PublishedAt, Source: cfg.Source, Locales: res.Locales}
	mb, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode manifest: %w", err)
	}
	mb = append(mb, '\n')
	for name, body := range files {
		if err := writeIfChanged(filepath.Join(dir, name), body); err != nil {
			return nil, err
		}
	}
	// The manifest last, so it never names a file that is not there yet.
	if err := writeAtomic(filepath.Join(cfg.Out, manifestRelPath), mb); err != nil {
		return nil, err
	}
	return res, nil
}

// checkImages returns the images not yet published, and refuses if a
// published image would change bytes under the same name. Removed images stay
// published: installed clients may still hold their URLs.
func checkImages(cfg *Config) ([]ImageFile, error) {
	var fresh []ImageFile
	for _, ex := range cfg.Data.Exercises {
		for _, ref := range ex.Images {
			img := cfg.Data.Images[ref.ID]
			pub, err := os.ReadFile(filepath.Join(cfg.Out, imagesRelDir, img.Name))
			if errors.Is(err, os.ErrNotExist) {
				fresh = append(fresh, img)
				continue
			}
			if err != nil {
				return nil, err
			}
			cur, err := os.ReadFile(img.Path)
			if err != nil {
				return nil, err
			}
			if !bytes.Equal(pub, cur) {
				return nil, fmt.Errorf("refusing to publish: images/%s differs from the published copy; a changed image needs a new id", img.Name)
			}
		}
	}
	return fresh, nil
}

// Render builds each locale's published items, en first, then the other
// locales in taxonomy order. Each item has the shape the retired API's export
// served, so existing consumers read it unchanged.
func Render(d *Data, imageBase string) ([]collection, error) {
	var cols []collection
	for _, code := range d.Taxonomy.Locales {
		c := collection{code: code}
		for _, ex := range d.Exercises {
			b, err := marshal(publish(d, ex, code, imageBase))
			if err != nil {
				return nil, fmt.Errorf("encode %s: %w", ex.Slug, err)
			}
			c.items = append(c.items, b)
		}
		cols = append(cols, c)
	}
	return cols, nil
}

func publish(d *Data, ex ExerciseFile, code, imageBase string) Exercise {
	out := Exercise{
		ID: ex.ID, Slug: ex.Slug, SourceID: ex.SourceID, Status: "published",
		CreatedAt: ex.CreatedAt, UpdatedAt: ex.UpdatedAt, RevisionID: RevisionID(ex),
		MuscleGroup: ex.MuscleGroup, SecondaryMuscles: ex.SecondaryMuscles,
		Category: ex.Category, Equipment: ex.Equipment,
		Mechanic: ex.Mechanic, Force: ex.Force, Level: ex.Level,
		Images: []Image{}, VideoIDs: ex.VideoIDs,
		License: ex.License, AttributionText: ex.AttributionText, SourceURL: ex.SourceURL,
	}
	if out.VideoIDs == nil {
		out.VideoIDs = []string{}
	}
	for _, ref := range ex.Images {
		f := d.Images[ref.ID]
		u := imageBase + "/" + f.Name
		w, h := f.Width, f.Height
		out.Images = append(out.Images, Image{
			ID: ref.ID, URL: u, Width: &w, Height: &h, ContentType: f.ContentType,
			License: ref.License, AttributionText: ref.AttributionText,
			Variants: []ImageVariant{{Name: "full", URL: u, Width: &w, Height: &h, ContentType: f.ContentType}},
		})
	}
	en, tr := ex.Translations["en"], ex.Translations[code]
	t := Translation{
		RequestedLocale: code,
		Name:            en.Name, NameLocale: "en",
		Aliases: en.Aliases, AliasesLocale: "en",
		Instructions: en.Instructions, InstructionsLocale: "en",
	}
	if code != "en" {
		if tr.Name != "" {
			t.Name, t.NameLocale, t.NameMachineOrigin = tr.Name, code, tr.NameMachineOrigin
		}
		if tr.Aliases != nil {
			t.Aliases, t.AliasesLocale, t.AliasesMachineOrigin = tr.Aliases, code, tr.AliasesMachineOrigin
		}
		if tr.Instructions != nil {
			t.Instructions, t.InstructionsLocale, t.InstructionsMachineOrigin = tr.Instructions, code, tr.InstructionsMachineOrigin
		}
	}
	out.Translation = t
	return out
}

// RevisionID is derived from the exercise's content, so it changes exactly
// when the exercise does and nobody maintains it by hand. UUID-shaped because
// consumers stored the API's revision UUIDs in the same column.
func RevisionID(ex ExerciseFile) string {
	b, _ := marshal(ex)
	s := sha256.Sum256(b)
	h := hex.EncodeToString(s[:16])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

func sameShas(a, b []Locale) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Code != b[i].Code || a[i].SHA256 != b[i].SHA256 {
			return false
		}
	}
	return true
}

func readManifest(out string) (*Manifest, error) {
	b, err := os.ReadFile(filepath.Join(out, manifestRelPath))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("parse %s: %w", manifestRelPath, err)
	}
	return &m, nil
}

func checkShrink(cfg *Config, old *Manifest, cols []collection) error {
	if old == nil || cfg.ConfirmRemovals {
		return nil
	}
	have := map[string]bool{}
	for _, c := range cols {
		have[c.code] = true
	}
	for _, l := range old.Locales {
		if !have[l.Code] {
			return fmt.Errorf("refusing to publish: locale %s is in the published manifest but not in this run (consumers purge dropped locales); re-run with -confirm-removals if this is intended", l.Code)
		}
		if l.Code == "en" && len(cols[0].items)*shrinkDenominator < l.Total*shrinkNumerator {
			return fmt.Errorf("refusing to publish: en has %d exercises, the published catalog has %d (less than half); re-run with -confirm-removals if this is intended", len(cols[0].items), l.Total)
		}
	}
	return nil
}

func writeIfChanged(path string, body []byte) error {
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, body) {
		return nil
	}
	return writeAtomic(path, body)
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp for %s: %w", path, err)
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	if err := os.Chmod(name, 0o644); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return fmt.Errorf("rename %s: %w", path, err)
	}
	return nil
}

func encode(items [][]byte) []byte {
	var b bytes.Buffer
	b.WriteString(`{"exercises":[`)
	for i, it := range items {
		if i > 0 {
			b.WriteByte(',')
		}
		b.Write(it)
	}
	b.WriteString(`],"total":`)
	b.WriteString(strconv.Itoa(len(items)))
	b.WriteString("}\n")
	return b.Bytes()
}
