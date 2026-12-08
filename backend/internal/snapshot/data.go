package snapshot

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	_ "golang.org/x/image/webp"
)

// ExerciseFile is one exercises/<slug>.json. Unknown fields are rejected so a
// typo in a contribution fails CI instead of being silently dropped.
type ExerciseFile struct {
	ID               string                     `json:"id"`
	Slug             string                     `json:"slug"`
	SourceID         *string                    `json:"source_id,omitempty"`
	CreatedAt        string                     `json:"created_at"`
	UpdatedAt        string                     `json:"updated_at"`
	MuscleGroup      string                     `json:"muscle_group"`
	SecondaryMuscles []string                   `json:"secondary_muscles"`
	Category         string                     `json:"category"`
	Equipment        string                     `json:"equipment"`
	Mechanic         *string                    `json:"mechanic,omitempty"`
	Force            *string                    `json:"force,omitempty"`
	Level            *string                    `json:"level,omitempty"`
	License          *string                    `json:"license,omitempty"`
	AttributionText  *string                    `json:"attribution_text,omitempty"`
	SourceURL        *string                    `json:"source_url,omitempty"`
	VideoIDs         []string                   `json:"video_ids,omitempty"`
	Images           []ImageRef                 `json:"images"`
	Translations     map[string]TranslationFile `json:"translations"`
}

// ImageRef points at images/<id>.<ext>. A new or replaced image gets a new id:
// published image URLs are immutable.
type ImageRef struct {
	ID              string  `json:"id"`
	License         *string `json:"license,omitempty"`
	AttributionText *string `json:"attribution_text,omitempty"`
}

// TranslationFile holds the fields really written in one locale. A field left
// out falls back to en when published.
type TranslationFile struct {
	Name                      string   `json:"name,omitempty"`
	NameMachineOrigin         bool     `json:"name_machine_origin,omitempty"`
	Aliases                   []string `json:"aliases,omitempty"`
	AliasesMachineOrigin      bool     `json:"aliases_machine_origin,omitempty"`
	Instructions              []string `json:"instructions,omitempty"`
	InstructionsMachineOrigin bool     `json:"instructions_machine_origin,omitempty"`
}

// UnmarshalJSON keeps an explicit empty aliases or instructions list distinct
// from an absent one: en always carries both, even when there are none (a few
// upstream exercises have no instructions).
func (t *TranslationFile) UnmarshalJSON(b []byte) error {
	type plain TranslationFile
	var p plain
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if _, ok := raw["aliases"]; ok && p.Aliases == nil {
		p.Aliases = []string{}
	}
	if _, ok := raw["instructions"]; ok && p.Instructions == nil {
		p.Instructions = []string{}
	}
	*t = TranslationFile(p)
	return nil
}

// Term is one allowed taxonomy value.
type Term struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

// Taxonomy is taxonomy.json: the locales and the allowed value per facet.
type Taxonomy struct {
	Locales     []string `json:"locales"`
	MuscleGroup []Term   `json:"muscle_group"`
	Equipment   []Term   `json:"equipment"`
	Category    []Term   `json:"category"`
	Mechanic    []Term   `json:"mechanic"`
	Force       []Term   `json:"force"`
	Level       []Term   `json:"level"`
}

// ImageFile is a validated file under images/.
type ImageFile struct {
	ID          string
	Name        string // file name, e.g. <id>.jpg
	Path        string
	ContentType string
	Width       int
	Height      int
}

// Data is the whole repository catalog, loaded and validated.
type Data struct {
	Taxonomy  Taxonomy
	Exercises []ExerciseFile // sorted by id
	Images    map[string]ImageFile
}

var (
	uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	slugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

var imageTypes = map[string]string{".jpg": "image/jpeg", ".png": "image/png", ".webp": "image/webp"}

// maxImageBytes keeps one contribution from bloating the repo and the Pages
// site (GitHub refuses files over 100 MB; Pages sites cap at 1 GB).
const maxImageBytes = 2 << 20

// Problems collects every validation failure so a contributor sees them all
// at once.
type Problems []string

func (p Problems) Error() string {
	return fmt.Sprintf("%d problem(s):\n  %s", len(p), strings.Join(p, "\n  "))
}

// Load reads and validates the catalog under root (the repository root).
func Load(root string) (*Data, error) {
	var probs Problems
	add := func(format string, a ...any) { probs = append(probs, fmt.Sprintf(format, a...)) }

	d := &Data{Images: map[string]ImageFile{}}
	if err := decodeStrict(filepath.Join(root, "taxonomy.json"), &d.Taxonomy); err != nil {
		return nil, Problems{fmt.Sprintf("taxonomy.json: %v", err)}
	}
	tax := d.Taxonomy
	if len(tax.Locales) == 0 || tax.Locales[0] != "en" {
		add("taxonomy.json: locales must start with en")
	}
	facets := map[string]map[string]bool{}
	for name, terms := range map[string][]Term{
		"muscle_group": tax.MuscleGroup, "equipment": tax.Equipment, "category": tax.Category,
		"mechanic": tax.Mechanic, "force": tax.Force, "level": tax.Level,
	} {
		set := map[string]bool{}
		for _, t := range terms {
			if !slugRe.MatchString(t.Slug) || t.Label == "" || set[t.Slug] {
				add("taxonomy.json: %s: bad or duplicate term %q", name, t.Slug)
			}
			set[t.Slug] = true
		}
		facets[name] = set
	}
	locales := map[string]bool{}
	for _, l := range tax.Locales {
		locales[l] = true
	}

	entries, err := os.ReadDir(filepath.Join(root, "images"))
	if err != nil {
		return nil, fmt.Errorf("read images/: %w", err)
	}
	for _, e := range entries {
		name := e.Name()
		ext := filepath.Ext(name)
		id := strings.TrimSuffix(name, ext)
		ct, ok := imageTypes[ext]
		if e.IsDir() || !ok || !uuidRe.MatchString(id) {
			add("images/%s: must be <uuid>.jpg, .png or .webp", name)
			continue
		}
		if _, dup := d.Images[id]; dup {
			add("images/%s: another file has the same id", name)
			continue
		}
		p := filepath.Join(root, "images", name)
		img, err := inspectImage(p, ct)
		if err != nil {
			add("images/%s: %v", name, err)
			continue
		}
		img.ID, img.Name, img.Path = id, name, p
		d.Images[id] = img
	}

	files, err := filepath.Glob(filepath.Join(root, "exercises", "*.json"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		add("exercises/: no exercise files")
	}
	ids, slugs, imgUsed := map[string]string{}, map[string]bool{}, map[string]string{}
	for _, f := range files {
		base := filepath.Base(f)
		var ex ExerciseFile
		if err := decodeStrict(f, &ex); err != nil {
			add("exercises/%s: %v", base, err)
			continue
		}
		where := "exercises/" + base
		if !slugRe.MatchString(ex.Slug) || base != ex.Slug+".json" {
			add("%s: slug %q must be lowercase-with-dashes and match the file name", where, ex.Slug)
		}
		if slugs[ex.Slug] {
			add("%s: duplicate slug %q", where, ex.Slug)
		}
		slugs[ex.Slug] = true
		if !uuidRe.MatchString(ex.ID) {
			add("%s: id %q is not a lowercase UUID", where, ex.ID)
		} else if other, dup := ids[ex.ID]; dup {
			add("%s: id %s is also used by %s", where, ex.ID, other)
		}
		ids[ex.ID] = base
		for _, ts := range []struct{ name, v string }{{"created_at", ex.CreatedAt}, {"updated_at", ex.UpdatedAt}} {
			if _, err := time.Parse(time.RFC3339Nano, ts.v); err != nil {
				add("%s: %s %q is not an RFC 3339 time", where, ts.name, ts.v)
			}
		}
		check := func(facet, v string, required bool) {
			if v == "" && !required {
				return
			}
			if !facets[facet][v] {
				add("%s: %s %q is not in taxonomy.json", where, facet, v)
			}
		}
		check("muscle_group", ex.MuscleGroup, true)
		check("category", ex.Category, true)
		check("equipment", ex.Equipment, true)
		if ex.SecondaryMuscles == nil {
			add("%s: secondary_muscles is required (use [] for none)", where)
		}
		for _, m := range ex.SecondaryMuscles {
			check("muscle_group", m, true)
		}
		for facet, p := range map[string]*string{"mechanic": ex.Mechanic, "force": ex.Force, "level": ex.Level} {
			if p != nil {
				check(facet, *p, true)
			}
		}
		if ex.Images == nil {
			add("%s: images is required (use [] for none)", where)
		}
		for _, im := range ex.Images {
			if other, dup := imgUsed[im.ID]; dup {
				add("%s: image %s is also used by %s", where, im.ID, other)
			}
			imgUsed[im.ID] = base
			if _, ok := d.Images[im.ID]; !ok {
				add("%s: image %s has no file under images/", where, im.ID)
			}
		}
		en, ok := ex.Translations["en"]
		if !ok || strings.TrimSpace(en.Name) == "" || en.Instructions == nil || en.Aliases == nil {
			add("%s: translations.en needs name, aliases and instructions ([] for none)", where)
		}
		if en.NameMachineOrigin || en.AliasesMachineOrigin || en.InstructionsMachineOrigin {
			add("%s: translations.en cannot be machine-translated", where)
		}
		for code, tr := range ex.Translations {
			if !locales[code] {
				add("%s: translation locale %q is not in taxonomy.json", where, code)
			}
			if tr.Name == "" && tr.Aliases == nil && tr.Instructions == nil {
				add("%s: translations.%s is empty", where, code)
			}
			for _, s := range append(append([]string{}, tr.Aliases...), tr.Instructions...) {
				if strings.TrimSpace(s) == "" {
					add("%s: translations.%s has an empty alias or instruction", where, code)
				}
			}
		}
		d.Exercises = append(d.Exercises, ex)
	}
	for id, img := range d.Images {
		if _, ok := imgUsed[id]; !ok {
			add("images/%s: not used by any exercise", img.Name)
		}
	}
	if len(probs) > 0 {
		sort.Strings(probs)
		return nil, probs
	}
	sort.Slice(d.Exercises, func(i, j int) bool { return d.Exercises[i].ID < d.Exercises[j].ID })
	return d, nil
}

func decodeStrict(path string, dst any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("trailing data after the JSON object")
	}
	return nil
}

func inspectImage(path, wantType string) (ImageFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return ImageFile{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return ImageFile{}, err
	}
	if st.Size() > maxImageBytes {
		return ImageFile{}, fmt.Errorf("%d bytes, over the %d limit", st.Size(), maxImageBytes)
	}
	// A full decode, not DecodeConfig: a truncated file has a valid header.
	img, format, err := image.Decode(f)
	if err != nil {
		return ImageFile{}, fmt.Errorf("not a readable image: %v", err)
	}
	b := img.Bounds()
	if "image/"+format != wantType {
		return ImageFile{}, fmt.Errorf("content is %s but the extension says %s", format, wantType)
	}
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return ImageFile{}, errors.New("zero size")
	}
	return ImageFile{ContentType: wantType, Width: b.Dx(), Height: b.Dy()}, nil
}
