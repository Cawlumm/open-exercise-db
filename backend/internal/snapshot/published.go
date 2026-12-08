package snapshot

// The published item shape. It is the compatibility contract every consumer
// reads (docs/API_POLICY.md): fields are only ever added. It is exactly what
// the retired hosted API's /exercises/export served, so clients written
// against the API read the static files unchanged.

// Exercise is one item of v1/exercises.<locale>.<sha16>.json.
type Exercise struct {
	ID               string   `json:"id"`
	Slug             string   `json:"slug"`
	SourceID         *string  `json:"source_id,omitempty"`
	Status           string   `json:"status"`
	CreatedAt        string   `json:"created_at"`
	UpdatedAt        string   `json:"updated_at"`
	RevisionID       string   `json:"revision_id"`
	MuscleGroup      string   `json:"muscle_group"`
	SecondaryMuscles []string `json:"secondary_muscles"`
	Category         string   `json:"category"`
	Equipment        string   `json:"equipment"`
	Mechanic         *string  `json:"mechanic,omitempty"`
	Force            *string  `json:"force,omitempty"`
	Level            *string  `json:"level,omitempty"`
	Images           []Image  `json:"images"`
	VideoIDs         []string `json:"video_ids"`
	License          *string  `json:"license,omitempty"`
	AttributionText  *string  `json:"attribution_text,omitempty"`
	SourceURL        *string  `json:"source_url,omitempty"`

	Translation Translation `json:"translation"`
}

// Image is one exercise image with an absolute, immutable URL.
type Image struct {
	ID              string         `json:"id"`
	URL             string         `json:"url"`
	Width           *int           `json:"width,omitempty"`
	Height          *int           `json:"height,omitempty"`
	ContentType     string         `json:"content_type"`
	License         *string        `json:"license,omitempty"`
	AttributionText *string        `json:"attribution_text,omitempty"`
	Variants        []ImageVariant `json:"variants"`
}

// ImageVariant is one rendition. Only "full" exists, with the same URL as
// Image.URL.
type ImageVariant struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Width       *int   `json:"width,omitempty"`
	Height      *int   `json:"height,omitempty"`
	ContentType string `json:"content_type"`
}

// Translation is the locale-resolved text. Each field reports the locale it
// was actually served in (en when the requested locale lacks it) and whether
// it is an unreviewed machine translation.
type Translation struct {
	RequestedLocale string `json:"requested_locale"`

	Name              string `json:"name"`
	NameLocale        string `json:"name_locale"`
	NameMachineOrigin bool   `json:"name_machine_origin"`

	Aliases              []string `json:"aliases"`
	AliasesLocale        string   `json:"aliases_locale"`
	AliasesMachineOrigin bool     `json:"aliases_machine_origin"`

	Instructions              []string `json:"instructions"`
	InstructionsLocale        string   `json:"instructions_locale"`
	InstructionsMachineOrigin bool     `json:"instructions_machine_origin"`
}
