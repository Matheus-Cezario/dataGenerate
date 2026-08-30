package generate

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// GenerateWord generates one or more random words
func GenerateWord(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	count := ParseIntParam(params, rawArgs, 0, "count", 1)
	if count < 1 {
		count = 1
	}
	result := make([]string, count)
	for i := 0; i < count; i++ {
		result[i] = Words[ctx.RNG.Intn(len(Words))]
	}
	return strings.Join(result, " ")
}

// GenerateSentence generates a random sentence
func GenerateSentence(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	wordsCount := ParseIntParam(params, rawArgs, 0, "words", 6)
	if wordsCount < 2 {
		wordsCount = 2
	}
	words := make([]string, wordsCount)
	for i := 0; i < wordsCount; i++ {
		words[i] = Words[ctx.RNG.Intn(len(Words))]
	}
	sentence := strings.Join(words, " ")
	// Capitalize first letter and add period
	runes := []rune(sentence)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes) + "."
}

// GenerateParagraph generates a paragraph with multiple sentences
func GenerateParagraph(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	sentenceCount := ParseIntParam(params, rawArgs, 0, "sentences", 3)
	if sentenceCount < 1 {
		sentenceCount = 1
	}
	sentences := make([]string, sentenceCount)
	for i := 0; i < sentenceCount; i++ {
		sentences[i] = GenerateSentence(ctx, nil, []string{fmt.Sprintf("%d", ctx.RNG.Intn(6)+4)})
	}
	return strings.Join(sentences, " ")
}

// GenerateText generates a block of text constrained by characters
func GenerateText(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	maxChars := ParseIntParam(params, rawArgs, 0, "maxChars", 200)
	if maxChars < 10 {
		maxChars = 10
	}
	var b strings.Builder
	for b.Len() < maxChars {
		s := GenerateSentence(ctx, nil, nil)
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		b.WriteString(s)
	}
	res := b.String()
	if len(res) > maxChars {
		res = res[:maxChars]
		// trim to last word boundary if possible
		if lastSpace := strings.LastIndex(res, " "); lastSpace > maxChars/2 {
			res = res[:lastSpace] + "."
		}
	}
	return res
}

// GenerateSlug generates a URL-friendly slug
func GenerateSlug(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	value := ParseStringParam(params, rawArgs, 0, "value", "")
	sep := ParseStringParam(params, rawArgs, 1, "separator", "-")

	if value != "" {
		if strings.HasPrefix(value, "__") {
			field := strings.TrimPrefix(value, "__")
			if val, ok := ctx.Row[field]; ok {
				return Slugify(fmt.Sprintf("%v", val), sep)
			}
		}
		return Slugify(value, sep)
	}

	w1 := Words[ctx.RNG.Intn(len(Words))]
	w2 := Words[ctx.RNG.Intn(len(Words))]
	w3 := Words[ctx.RNG.Intn(len(Words))]
	return Slugify(fmt.Sprintf("%s %s %s", w1, w2, w3), sep)
}

// GenerateTemplate interpolates values from current row into a pattern like "{name} <{email}>"
func GenerateTemplate(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	pattern := ParseStringParam(params, rawArgs, 0, "pattern", "")
	defaultVal := ParseStringParam(params, rawArgs, 1, "default", "")

	re := regexp.MustCompile(`\{([^{}]+)\}`)
	return re.ReplaceAllStringFunc(pattern, func(match string) string {
		key := strings.Trim(match, "{}")
		key = strings.TrimSpace(key)
		if val, ok := ctx.Row[key]; ok && val != nil {
			return fmt.Sprintf("%v", val)
		}
		return defaultVal
	})
}

// GeneratePattern replaces mask characters: # -> digit, ? -> lowercase, ! -> uppercase, * -> alnum
func GeneratePattern(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	mask := ParseStringParam(params, rawArgs, 0, "mask", "###-???")

	var b strings.Builder
	for _, r := range mask {
		switch r {
		case '#':
			b.WriteByte(decChars[ctx.RNG.Intn(len(decChars))])
		case '?':
			b.WriteByte(byte('a' + ctx.RNG.Intn(26)))
		case '!':
			b.WriteByte(byte('A' + ctx.RNG.Intn(26)))
		case '*':
			b.WriteByte(alnumChars[ctx.RNG.Intn(len(alnumChars))])
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// GenerateColor generates a random color (hex, rgb, or name)
func GenerateColor(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	format := ParseStringParam(params, rawArgs, 0, "valueFormat", "hex")
	item := ColorMap[ctx.RNG.Intn(len(ColorMap))]

	switch strings.ToLower(format) {
	case "name", "nome":
		return item.Name
	case "rgb":
		return item.RGB
	default:
		return item.Hex
	}
}

// GenerateImageUrl generates a placeholder image URL
func GenerateImageUrl(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	width := ParseIntParam(params, rawArgs, 0, "width", 640)
	height := ParseIntParam(params, rawArgs, 1, "height", 480)
	seed := ctx.RNG.Intn(1000000)
	return fmt.Sprintf("https://picsum.photos/seed/%d/%d/%d", seed, width, height)
}

// GenerateDomain generates a domain name
func GenerateDomain(ctx *Context) string {
	prefix := CompanyPrefixes[ctx.RNG.Intn(len(CompanyPrefixes))]
	root := CompanyRoots[ctx.RNG.Intn(len(CompanyRoots))]
	tld := TLDs[ctx.RNG.Intn(len(TLDs))]
	return fmt.Sprintf("%s-%s.%s", Slugify(prefix, ""), Slugify(root, ""), tld)
}

// GenerateURL generates a realistic website URL
func GenerateURL(ctx *Context) string {
	domain := GenerateDomain(ctx)
	paths := []string{"products", "about", "contact", "blog", "services", "docs", "app"}
	path := paths[ctx.RNG.Intn(len(paths))]
	return fmt.Sprintf("https://%s/%s", domain, path)
}

// GenerateIPv4 generates an IPv4 address
func GenerateIPv4(ctx *Context) string {
	return fmt.Sprintf("%d.%d.%d.%d",
		ctx.RNG.Intn(220)+1,
		ctx.RNG.Intn(256),
		ctx.RNG.Intn(256),
		ctx.RNG.Intn(254)+1,
	)
}

// GenerateIPv6 generates an IPv6 address
func GenerateIPv6(ctx *Context) string {
	parts := make([]string, 8)
	for i := 0; i < 8; i++ {
		parts[i] = fmt.Sprintf("%04x", ctx.RNG.Intn(65536))
	}
	return strings.Join(parts, ":")
}

// GenerateMacAddress generates a MAC address
func GenerateMacAddress(ctx *Context) string {
	parts := make([]string, 6)
	for i := 0; i < 6; i++ {
		parts[i] = fmt.Sprintf("%02X", ctx.RNG.Intn(256))
	}
	return strings.Join(parts, ":")
}

// GenerateUserAgent generates a browser User Agent string
func GenerateUserAgent(ctx *Context) string {
	return UserAgents[ctx.RNG.Intn(len(UserAgents))]
}

// GenerateFileName generates a random file name
func GenerateFileName(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	ext := ParseStringParam(params, rawArgs, 0, "extension", "")
	if ext == "" {
		ext = FileExtensions[ctx.RNG.Intn(len(FileExtensions))]
	}
	ext = strings.TrimPrefix(ext, ".")
	w1 := Words[ctx.RNG.Intn(len(Words))]
	w2 := Words[ctx.RNG.Intn(len(Words))]
	return fmt.Sprintf("%s_%s.%s", w1, w2, ext)
}

// GenerateMimeType generates a random MIME type
func GenerateMimeType(ctx *Context) string {
	return MimeTypes[ctx.RNG.Intn(len(MimeTypes))]
}
