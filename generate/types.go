package generate

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Context encapsulates execution state for a generation run and individual row
type Context struct {
	RNG           *rand.Rand
	Row           map[string]interface{}
	FieldName     string
	Counters      map[string]int
	SeqIndices    map[string]int
	UniqueTrackers map[string]map[string]bool
}

// NewContext creates a new generation context with optional seed
func NewContext(seed *int64) *Context {
	var src rand.Source
	if seed != nil {
		src = rand.NewSource(*seed)
	} else {
		src = rand.NewSource(time.Now().UnixNano())
	}
	return &Context{
		RNG:            rand.New(src),
		Row:            make(map[string]interface{}),
		Counters:       make(map[string]int),
		SeqIndices:     make(map[string]int),
		UniqueTrackers: make(map[string]map[string]bool),
	}
}

// ResetRow resets the current row map for generating a new document
func (c *Context) ResetRow() {
	c.Row = make(map[string]interface{})
}

// GeneratorFunc defines the signature of a generator
type GeneratorFunc func(ctx *Context, params map[string]interface{}) (interface{}, error)

// TransformFunc defines the signature of a transform pipe
type TransformFunc func(val interface{}, params map[string]interface{}) (interface{}, error)

// FieldSpec represents parsed instructions for a field
type FieldSpec struct {
	Method     string
	Params     map[string]interface{}
	RawArgs    []string
	Transforms []TransformStep
	Nullable   float64
	Unique     bool
	IsLiteral  bool
	LiteralVal interface{}
}

// TransformStep holds a transform method name and its parameters
type TransformStep struct {
	Method string
	Params map[string]interface{}
}

// Options configure the generation execution
type Options struct {
	Seed *int64 `json:"seed,omitempty"`
}

// Option is a functional option for Generate
type Option func(*Options)

// WithSeed sets the random seed for deterministic generation
func WithSeed(seed int64) Option {
	return func(o *Options) {
		o.Seed = &seed
	}
}

// Helper utility functions

func ParseStringParam(params map[string]interface{}, rawArgs []string, index int, key string, fallback string) string {
	if key != "" {
		if val, ok := params[key]; ok && val != nil {
			return fmt.Sprintf("%v", val)
		}
	}
	argKey := fmt.Sprintf("arg%d", index)
	if val, ok := params[argKey]; ok && val != nil {
		return fmt.Sprintf("%v", val)
	}
	if len(rawArgs) > index {
		return rawArgs[index]
	}
	return fallback
}

func ParseIntParam(params map[string]interface{}, rawArgs []string, index int, key string, fallback int) int {
	checkVal := func(val interface{}) (int, bool) {
		switch v := val.(type) {
		case int:
			return v, true
		case int64:
			return int(v), true
		case float64:
			return int(v), true
		case string:
			if parsed, err := strconv.Atoi(v); err == nil {
				return parsed, true
			}
		}
		return 0, false
	}

	if key != "" {
		if val, ok := params[key]; ok && val != nil {
			if num, ok := checkVal(val); ok {
				return num
			}
		}
	}
	argKey := fmt.Sprintf("arg%d", index)
	if val, ok := params[argKey]; ok && val != nil {
		if num, ok := checkVal(val); ok {
			return num
		}
	}
	if len(rawArgs) > index {
		if parsed, err := strconv.Atoi(rawArgs[index]); err == nil {
			return parsed
		}
	}
	return fallback
}

func ParseFloatParam(params map[string]interface{}, rawArgs []string, index int, key string, fallback float64) float64 {
	checkVal := func(val interface{}) (float64, bool) {
		switch v := val.(type) {
		case float64:
			return v, true
		case float32:
			return float64(v), true
		case int:
			return float64(v), true
		case int64:
			return float64(v), true
		case string:
			if parsed, err := strconv.ParseFloat(v, 64); err == nil {
				return parsed, true
			}
		}
		return 0, false
	}

	if key != "" {
		if val, ok := params[key]; ok && val != nil {
			if num, ok := checkVal(val); ok {
				return num
			}
		}
	}
	argKey := fmt.Sprintf("arg%d", index)
	if val, ok := params[argKey]; ok && val != nil {
		if num, ok := checkVal(val); ok {
			return num
		}
	}
	if len(rawArgs) > index {
		if parsed, err := strconv.ParseFloat(rawArgs[index], 64); err == nil {
			return parsed
		}
	}
	return fallback
}

func ParseBoolParam(params map[string]interface{}, rawArgs []string, index int, key string, fallback bool) bool {
	checkVal := func(val interface{}) (bool, bool) {
		switch v := val.(type) {
		case bool:
			return v, true
		case string:
			lower := strings.ToLower(strings.TrimSpace(v))
			if lower == "true" || lower == "1" || lower == "yes" || lower == "y" || lower == "t" {
				return true, true
			}
			if lower == "false" || lower == "0" || lower == "no" || lower == "n" || lower == "f" {
				return false, true
			}
		}
		return false, false
	}

	if key != "" {
		if val, ok := params[key]; ok && val != nil {
			if b, ok := checkVal(val); ok {
				return b
			}
		}
	}
	argKey := fmt.Sprintf("arg%d", index)
	if val, ok := params[argKey]; ok && val != nil {
		if b, ok := checkVal(val); ok {
			return b
		}
	}
	if len(rawArgs) > index {
		if b, ok := checkVal(rawArgs[index]); ok {
			return b
		}
	}
	return fallback
}

// Slugify converts text into a URL-friendly slug
func Slugify(text string, sep string) string {
	if sep == "" {
		sep = "-"
	}
	// normalize remove accents
	var b strings.Builder
	for _, r := range text {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(unicode.ToLower(r))
		case r == ' ' || r == '-' || r == '_' || r == '.':
			b.WriteString(sep)
		default:
			// unaccent simple mapping
			unaccented := removeAccent(r)
			if unaccented != 0 {
				b.WriteRune(unaccented)
			}
		}
	}
	result := b.String()
	// collapse multiple separators
	re := regexp.MustCompile(regexp.QuoteMeta(sep) + `+`)
	result = re.ReplaceAllString(result, sep)
	return strings.Trim(result, sep)
}

func removeAccent(r rune) rune {
	switch r {
	case 'á', 'à', 'ã', 'â', 'ä', 'Á', 'À', 'Ã', 'Â', 'Ä':
		return 'a'
	case 'é', 'è', 'ê', 'ë', 'É', 'È', 'Ê', 'Ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï', 'Í', 'Ì', 'Î', 'Ï':
		return 'i'
	case 'ó', 'ò', 'õ', 'ô', 'ö', 'Ó', 'Ò', 'Õ', 'Ô', 'Ö':
		return 'o'
	case 'ú', 'ù', 'û', 'ü', 'Ú', 'Ù', 'Û', 'Ü':
		return 'u'
	case 'ç', 'Ç':
		return 'c'
	case 'ñ', 'Ñ':
		return 'n'
	}
	return 0
}
