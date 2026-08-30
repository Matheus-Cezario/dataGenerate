package generate

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Generate is the main entry point to produce mock data matching the given schema
func Generate(inputSchema interface{}, quantity int, opts ...Option) ([]map[string]interface{}, error) {
	if quantity < 1 {
		quantity = 1
	}

	options := &Options{}
	for _, opt := range opts {
		opt(options)
	}

	// Normalize input schema to map[string]interface{}
	schemaMap, err := normalizeSchema(inputSchema)
	if err != nil {
		return nil, err
	}

	// Parse field specifications
	specs := make(map[string]*FieldSpec)
	for key, val := range schemaMap {
		spec, err := ParseFieldSpec(key, val)
		if err != nil {
			return nil, fmt.Errorf("field '%s': %w", key, err)
		}
		specs[key] = spec
	}

	// Resolve field order (topological sort based on dependencies)
	fieldOrder := ResolveFieldOrder(specs)

	ctx := NewContext(options.Seed)
	listData := make([]map[string]interface{}, quantity)

	for i := 0; i < quantity; i++ {
		ctx.ResetRow()
		row := make(map[string]interface{})

		for _, key := range fieldOrder {
			spec := specs[key]
			ctx.FieldName = key

			// Check nullable probability
			if spec.Nullable > 0 && ctx.RNG.Float64() < spec.Nullable {
				row[key] = nil
				ctx.Row[key] = nil
				continue
			}

			// Generate value with uniqueness retry support
			var finalVal interface{}
			maxAttempts := 50
			if spec.Unique {
				if ctx.UniqueTrackers[key] == nil {
					ctx.UniqueTrackers[key] = make(map[string]bool)
				}
				for attempt := 0; attempt < maxAttempts; attempt++ {
					val, err := GenerateFieldValue(ctx, spec)
					if err != nil {
						return nil, fmt.Errorf("field '%s': %w", key, err)
					}
					// Apply transforms
					val, err = ApplyTransforms(val, spec.Transforms)
					if err != nil {
						return nil, fmt.Errorf("field '%s' transform error: %w", key, err)
					}
					keyStr := fmt.Sprintf("%v", val)
					if !ctx.UniqueTrackers[key][keyStr] {
						ctx.UniqueTrackers[key][keyStr] = true
						finalVal = val
						break
					}
				}
				if finalVal == nil {
					// Fallback if unique pool exhausted
					val, _ := GenerateFieldValue(ctx, spec)
					finalVal, _ = ApplyTransforms(val, spec.Transforms)
				}
			} else {
				val, err := GenerateFieldValue(ctx, spec)
				if err != nil {
					return nil, fmt.Errorf("field '%s': %w", key, err)
				}
				// Apply transforms
				finalVal, err = ApplyTransforms(val, spec.Transforms)
				if err != nil {
					return nil, fmt.Errorf("field '%s' transform error: %w", key, err)
				}
			}

			row[key] = finalVal
			ctx.Row[key] = finalVal
		}

		listData[i] = row
	}

	return listData, nil
}

// normalizeSchema converts various input formats (map[string]string, map[string]interface{}, json bytes/string) to map[string]interface{}
func normalizeSchema(input interface{}) (map[string]interface{}, error) {
	switch v := input.(type) {
	case map[string]interface{}:
		return v, nil
	case map[string]string:
		res := make(map[string]interface{}, len(v))
		for k, val := range v {
			res[k] = val
		}
		return res, nil
	case string:
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(v), &m); err != nil {
			return nil, fmt.Errorf("invalid json schema: %w", err)
		}
		return m, nil
	case []byte:
		var m map[string]interface{}
		if err := json.Unmarshal(v, &m); err != nil {
			return nil, fmt.Errorf("invalid json schema: %w", err)
		}
		return m, nil
	default:
		// Attempt json round-trip for structs or other maps
		b, err := json.Marshal(input)
		if err != nil {
			return nil, fmt.Errorf("unsupported schema type: %T", input)
		}
		var m map[string]interface{}
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, fmt.Errorf("unsupported schema format: %w", err)
		}
		return m, nil
	}
}

// ParseFieldSpec parses a field declaration into a FieldSpec struct
func ParseFieldSpec(fieldName string, raw interface{}) (*FieldSpec, error) {
	spec := &FieldSpec{
		Params: make(map[string]interface{}),
	}

	switch v := raw.(type) {
	case string:
		// Check for pipe syntax: "method:args | transform1 | transform2:args"
		pipeParts := strings.Split(v, "|")
		genPart := strings.TrimSpace(pipeParts[0])

		if len(pipeParts) > 1 {
			for _, tPart := range pipeParts[1:] {
				tPart = strings.TrimSpace(tPart)
				if tPart == "" {
					continue
				}
				tSub := strings.Split(tPart, ":")
				tMethod := strings.TrimSpace(tSub[0])
				tParams := make(map[string]interface{})
				if len(tSub) > 1 {
					for i, arg := range tSub[1:] {
						tParams[fmt.Sprintf("arg%d", i)] = strings.TrimSpace(arg)
					}
				}
				spec.Transforms = append(spec.Transforms, TransformStep{
					Method: tMethod,
					Params: tParams,
				})
			}
		}

		parts := strings.Split(genPart, ":")
		if len(parts) == 0 || parts[0] == "" {
			spec.IsLiteral = true
			spec.LiteralVal = ""
			return spec, nil
		}

		spec.Method = strings.TrimSpace(parts[0])
		if len(parts) > 1 {
			spec.RawArgs = parts[1:]
		}

	case map[string]interface{}:
		if methodVal, ok := v["method"]; ok && methodVal != nil {
			spec.Method = fmt.Sprintf("%v", methodVal)
		}
		for k, val := range v {
			if k == "method" {
				continue
			}
			if k == "transform" {
				spec.Transforms = parseTransformsFromMap(val)
				continue
			}
			if k == "nullable" {
				spec.Nullable = ParseFloatParam(map[string]interface{}{"nullable": val}, nil, 0, "nullable", 0.0)
				continue
			}
			if k == "unique" {
				spec.Unique = ParseBoolParam(map[string]interface{}{"unique": val}, nil, 0, "unique", false)
				continue
			}
			spec.Params[k] = val
		}

	default:
		// Constant literal (int, bool, float, etc.)
		spec.IsLiteral = true
		spec.LiteralVal = v
	}

	return spec, nil
}

func parseTransformsFromMap(raw interface{}) []TransformStep {
	var steps []TransformStep
	switch t := raw.(type) {
	case string:
		steps = append(steps, TransformStep{Method: strings.TrimSpace(t), Params: make(map[string]interface{})})
	case map[string]interface{}:
		method := ""
		if m, ok := t["method"]; ok {
			method = fmt.Sprintf("%v", m)
		}
		params := make(map[string]interface{})
		for k, v := range t {
			if k != "method" {
				params[k] = v
			}
		}
		steps = append(steps, TransformStep{Method: method, Params: params})
	case []interface{}:
		for _, item := range t {
			subSteps := parseTransformsFromMap(item)
			steps = append(steps, subSteps...)
		}
	}
	return steps
}

// ResolveFieldOrder orders fields so dependencies (e.g. '__name') are executed first
func ResolveFieldOrder(specs map[string]*FieldSpec) []string {
	var order []string
	visited := make(map[string]bool)

	// helper to detect dependencies
	getDeps := func(spec *FieldSpec) []string {
		var deps []string
		refRe := regexp.MustCompile(`__([a-zA-Z0-9_]+)`)
		tmplRe := regexp.MustCompile(`\{([a-zA-Z0-9_]+)\}`)

		checkStr := func(s string) {
			for _, match := range refRe.FindAllStringSubmatch(s, -1) {
				if len(match) > 1 {
					deps = append(deps, match[1])
				}
			}
			for _, match := range tmplRe.FindAllStringSubmatch(s, -1) {
				if len(match) > 1 {
					deps = append(deps, match[1])
				}
			}
		}

		for _, arg := range spec.RawArgs {
			checkStr(arg)
		}
		for _, val := range spec.Params {
			if s, ok := val.(string); ok {
				checkStr(s)
			}
		}
		return deps
	}

	var visit func(key string)
	visit = func(key string) {
		if visited[key] {
			return
		}
		visited[key] = true
		if spec, ok := specs[key]; ok {
			deps := getDeps(spec)
			for _, dep := range deps {
				if _, exists := specs[dep]; exists && !visited[dep] {
					visit(dep)
				}
			}
		}
		order = append(order, key)
	}

	keys := make([]string, 0, len(specs))
	for key := range specs {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		if !visited[key] {
			visit(key)
		}
	}

	return order
}

// GenerateFieldValue calls the appropriate generator for a FieldSpec
func GenerateFieldValue(ctx *Context, spec *FieldSpec) (interface{}, error) {
	if spec.IsLiteral {
		return spec.LiteralVal, nil
	}

	method := strings.ToLower(spec.Method)

	switch method {
	// People & Identity
	case "humanname", "name", "nome":
		return GenerateHumanName(ctx, spec.Params, spec.RawArgs), nil
	case "firstname", "primeironome":
		return GenerateFirstName(ctx, spec.Params, spec.RawArgs), nil
	case "lastname", "sobrenome":
		return GenerateLastName(ctx), nil
	case "email":
		return GenerateEmail(ctx, spec.Params, spec.RawArgs), nil
	case "username", "usuario", "usuário":
		return GenerateUsername(ctx, spec.Params, spec.RawArgs), nil
	case "password", "senha":
		return GeneratePassword(ctx, spec.Params, spec.RawArgs), nil
	case "phone", "phonenumber", "telefone", "celular":
		return GeneratePhone(ctx, spec.Params, spec.RawArgs), nil
	case "cpf":
		return GenerateCPF(ctx, spec.Params, spec.RawArgs), nil
	case "cnpj":
		return GenerateCNPJ(ctx, spec.Params, spec.RawArgs), nil
	case "rg":
		return GenerateRG(ctx, spec.Params, spec.RawArgs), nil

	// Location
	case "address", "endereco", "endereço":
		return GenerateAddress(ctx), nil
	case "street", "rua", "logradouro":
		return GenerateStreet(ctx), nil
	case "city", "cidade":
		return GenerateCity(ctx), nil
	case "state", "estado":
		return GenerateState(ctx, spec.Params, spec.RawArgs), nil
	case "country", "pais", "país":
		return GenerateCountry(ctx), nil
	case "postcode", "zipcode", "cep":
		return GeneratePostcode(ctx, spec.Params, spec.RawArgs), nil
	case "coordinates", "coordenadas":
		return GenerateCoordinates(ctx, spec.Params, spec.RawArgs), nil

	// Business
	case "company", "empresa":
		return GenerateCompany(ctx), nil
	case "jobtitle", "job", "cargo", "profissao", "profissão":
		return GenerateJobTitle(ctx), nil
	case "creditcard", "cartaodecredito", "cartao":
		return GenerateCreditCard(ctx, spec.Params, spec.RawArgs), nil
	case "currencycode", "moeda":
		return GenerateCurrencyCode(ctx), nil
	case "product", "productname", "produto":
		return GenerateProduct(ctx), nil
	case "category", "department", "categoria":
		return GenerateCategory(ctx), nil
	case "price", "preco", "preço":
		return GeneratePrice(ctx, spec.Params, spec.RawArgs), nil

	// Primitives & Numbers
	case "number", "numero", "número":
		return GenerateNumber(ctx, spec.Params, spec.RawArgs), nil
	case "integer", "int", "inteiro":
		return GenerateInteger(ctx, spec.Params, spec.RawArgs), nil
	case "float", "decimal":
		return GenerateFloat(ctx, spec.Params, spec.RawArgs), nil
	case "boolean", "bool", "booleano":
		return GenerateBoolean(ctx, spec.Params, spec.RawArgs), nil
	case "constant", "const", "constante":
		return GenerateConstant(spec.Params, spec.RawArgs), nil

	// Identifiers
	case "uuid", "uuidv4":
		return GenerateUUID(ctx, spec.Params, spec.RawArgs), nil
	case "objectid":
		return GenerateObjectId(ctx), nil
	case "randid", "rand_id":
		return GenerateRandID(ctx, spec.Params, spec.RawArgs), nil
	case "autoincrement", "counter", "contador":
		return GenerateAutoIncrement(ctx, spec.Params, spec.RawArgs), nil
	case "nanoid":
		return GenerateNanoID(ctx, spec.Params, spec.RawArgs), nil

	// Temporal / Dates
	case "date", "data":
		return GenerateDate(ctx, spec.Params, spec.RawArgs), nil
	case "isodate":
		return GenerateISODate(ctx, spec.Params, spec.RawArgs), nil
	case "timestamp", "unix":
		return GenerateTimestamp(ctx, spec.Params, spec.RawArgs), nil
	case "time", "hora", "horario", "horário":
		return GenerateTimeOfDay(ctx, spec.Params, spec.RawArgs), nil
	case "age", "idade":
		return GenerateAge(ctx, spec.Params, spec.RawArgs), nil

	// Text & Media
	case "word", "words", "palavra", "palavras":
		return GenerateWord(ctx, spec.Params, spec.RawArgs), nil
	case "sentence", "frase":
		return GenerateSentence(ctx, spec.Params, spec.RawArgs), nil
	case "paragraph", "paragrafo", "parágrafo":
		return GenerateParagraph(ctx, spec.Params, spec.RawArgs), nil
	case "text", "lorem", "texto":
		return GenerateText(ctx, spec.Params, spec.RawArgs), nil
	case "slug":
		return GenerateSlug(ctx, spec.Params, spec.RawArgs), nil
	case "template", "format":
		return GenerateTemplate(ctx, spec.Params, spec.RawArgs), nil
	case "pattern", "mask", "mascara", "máscara":
		return GeneratePattern(ctx, spec.Params, spec.RawArgs), nil
	case "color", "cor":
		return GenerateColor(ctx, spec.Params, spec.RawArgs), nil
	case "imageurl", "avatar", "imagem":
		return GenerateImageUrl(ctx, spec.Params, spec.RawArgs), nil
	case "url":
		return GenerateURL(ctx), nil
	case "domain", "dominio", "domínio":
		return GenerateDomain(ctx), nil
	case "ipv4":
		return GenerateIPv4(ctx), nil
	case "ipv6":
		return GenerateIPv6(ctx), nil
	case "macaddress", "mac":
		return GenerateMacAddress(ctx), nil
	case "useragent":
		return GenerateUserAgent(ctx), nil
	case "filename", "arquivo":
		return GenerateFileName(ctx, spec.Params, spec.RawArgs), nil
	case "mimetype":
		return GenerateMimeType(ctx), nil

	// Sequences & Selection
	case "choice", "choise", "escolha":
		return GenerateChoice(ctx, spec.Params, spec.RawArgs), nil
	case "chooseseveral", "choiceany", "choiseany", "sample", "amostra":
		return GenerateChooseSeveral(ctx, spec.Params, spec.RawArgs), nil
	case "sequence", "sequencia", "sequência":
		return GenerateSequence(ctx, spec.Params, spec.RawArgs), nil
	case "numericsequence":
		return GenerateNumericSequence(ctx, spec.Params, spec.RawArgs), nil
	case "randomsequence":
		return GenerateRandomSequence(ctx, spec.Params, spec.RawArgs), nil
	case "shuffle", "embaralhar":
		return GenerateShuffle(ctx, spec.Params, spec.RawArgs), nil

	// Structures
	case "object", "nested", "objeto":
		return GenerateObject(ctx, spec.Params, spec.RawArgs)
	case "array", "list", "lista":
		return GenerateArray(ctx, spec.Params, spec.RawArgs)

	default:
		// If unrecognized method but has raw string value, return as literal constant
		if len(spec.RawArgs) == 0 && spec.Method != "" {
			return spec.Method, nil
		}
		return "Not Found!", nil
	}
}
