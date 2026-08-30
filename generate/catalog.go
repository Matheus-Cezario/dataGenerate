package generate

// GeneratorInfo describes a generator method for documentation and catalog API
type GeneratorInfo struct {
	Name        string            `json:"name"`
	Category    string            `json:"category"`
	Description string            `json:"description"`
	Parameters  map[string]string `json:"parameters,omitempty"`
	Aliases     []string          `json:"aliases,omitempty"`
	Example     string            `json:"example"`
}

// TransformInfo describes a transform method
type TransformInfo struct {
	Name        string            `json:"name"`
	Category    string            `json:"category"`
	Description string            `json:"description"`
	Parameters  map[string]string `json:"parameters,omitempty"`
	Example     string            `json:"example"`
}

// GetCatalog returns all available generators and transforms
func GetCatalog() map[string]interface{} {
	generators := []GeneratorInfo{
		// People
		{
			Name:        "humanName",
			Category:    "People",
			Description: "Full person name with optional gender and format filter",
			Parameters:  map[string]string{"gender": "m | f | all", "valueFormat": "full | first | last"},
			Aliases:     []string{"name"},
			Example:     "name:m",
		},
		{
			Name:        "firstName",
			Category:    "People",
			Description: "First name only",
			Parameters:  map[string]string{"gender": "m | f | all"},
			Example:     "firstName:f",
		},
		{
			Name:        "lastName",
			Category:    "People",
			Description: "Surname / family name",
			Example:     "lastName",
		},
		{
			Name:        "email",
			Category:    "People",
			Description: "Email address, optionally based on a field name or domain",
			Parameters:  map[string]string{"name": "field reference (e.g. '__name')", "domain": "custom domain (e.g. 'company.com')"},
			Example:     "email:__name:company.com",
		},
		{
			Name:        "username",
			Category:    "People",
			Description: "User account name",
			Aliases:     []string{"userName"},
			Example:     "username",
		},
		{
			Name:        "password",
			Category:    "People",
			Description: "Random secure password",
			Parameters:  map[string]string{"length": "character count (default 12)", "special": "include symbols (default true)"},
			Example:     "password:16:true",
		},
		{
			Name:        "phone",
			Category:    "People",
			Description: "Telephone / cell phone number",
			Parameters:  map[string]string{"format": "br | us | international"},
			Aliases:     []string{"phoneNumber"},
			Example:     "phone:br",
		},
		{
			Name:        "cpf",
			Category:    "People",
			Description: "Valid Brazilian CPF document with checksum",
			Parameters:  map[string]string{"formatted": "true | false (default true)"},
			Example:     "cpf:true",
		},
		{
			Name:        "cnpj",
			Category:    "People",
			Description: "Valid Brazilian CNPJ company document with checksum",
			Parameters:  map[string]string{"formatted": "true | false (default true)"},
			Example:     "cnpj:true",
		},
		{
			Name:        "rg",
			Category:    "People",
			Description: "Brazilian RG identity document",
			Parameters:  map[string]string{"formatted": "true | false (default true)"},
			Example:     "rg:true",
		},

		// Location
		{
			Name:        "address",
			Category:    "Location",
			Description: "Full street address line",
			Example:     "address",
		},
		{
			Name:        "street",
			Category:    "Location",
			Description: "Street name and number",
			Example:     "street",
		},
		{
			Name:        "city",
			Category:    "Location",
			Description: "City name",
			Example:     "city",
		},
		{
			Name:        "state",
			Category:    "Location",
			Description: "State name or abbreviation",
			Parameters:  map[string]string{"abbr": "true for abbreviation (default false)"},
			Example:     "state:true",
		},
		{
			Name:        "country",
			Category:    "Location",
			Description: "Country name",
			Example:     "country",
		},
		{
			Name:        "postcode",
			Category:    "Location",
			Description: "Postal code / Brazilian CEP",
			Parameters:  map[string]string{"formatted": "true | false (default true)"},
			Aliases:     []string{"zipCode", "cep"},
			Example:     "postcode:true",
		},
		{
			Name:        "coordinates",
			Category:    "Location",
			Description: "Geographic latitude and longitude coordinates",
			Parameters:  map[string]string{"asObject": "true for {lat, lng}, false for [lat, lng]"},
			Example:     "coordinates:true",
		},

		// Business
		{
			Name:        "company",
			Category:    "Business",
			Description: "Company or business name",
			Example:     "company",
		},
		{
			Name:        "jobTitle",
			Category:    "Business",
			Description: "Job title / profession",
			Aliases:     []string{"job"},
			Example:     "jobTitle",
		},
		{
			Name:        "creditCard",
			Category:    "Business",
			Description: "Fictitious credit card number or brand",
			Parameters:  map[string]string{"brandOnly": "true | false"},
			Example:     "creditCard",
		},
		{
			Name:        "currencyCode",
			Category:    "Business",
			Description: "3-letter currency code (BRL, USD, EUR, etc.)",
			Example:     "currencyCode",
		},
		{
			Name:        "product",
			Category:    "Business",
			Description: "Commercial product name",
			Aliases:     []string{"productName"},
			Example:     "product",
		},
		{
			Name:        "category",
			Category:    "Business",
			Description: "Product category / department",
			Aliases:     []string{"department"},
			Example:     "category",
		},
		{
			Name:        "price",
			Category:    "Business",
			Description: "Random price within range",
			Parameters:  map[string]string{"min": "minimum price", "max": "maximum price", "precision": "decimal places (default 2)"},
			Example:     "price:10:200:2",
		},

		// Primitives & Numbers
		{
			Name:        "number",
			Category:    "Primitives",
			Description: "Random number within range",
			Parameters:  map[string]string{"start": "minimum value", "stop": "maximum value", "numberType": "int | float", "precision": "decimal places", "step": "step value"},
			Example:     "number:10:100",
		},
		{
			Name:        "integer",
			Category:    "Primitives",
			Description: "Random integer",
			Parameters:  map[string]string{"start": "minimum", "stop": "maximum", "step": "step"},
			Aliases:     []string{"int"},
			Example:     "integer:18:65",
		},
		{
			Name:        "float",
			Category:    "Primitives",
			Description: "Random float / decimal number",
			Parameters:  map[string]string{"start": "minimum", "stop": "maximum", "precision": "decimal places"},
			Example:     "float:0:1:4",
		},
		{
			Name:        "boolean",
			Category:    "Primitives",
			Description: "Random boolean (true/false)",
			Parameters:  map[string]string{"chance": "probability of true (0.0 to 1.0, default 0.5)"},
			Aliases:     []string{"bool"},
			Example:     "boolean:0.8",
		},
		{
			Name:        "constant",
			Category:    "Primitives",
			Description: "Returns fixed constant value",
			Aliases:     []string{"const"},
			Example:     "constant:active",
		},

		// Identifiers
		{
			Name:        "uuid",
			Category:    "Identifiers",
			Description: "UUID Version 4",
			Parameters:  map[string]string{"upper": "uppercase (default false)", "dashes": "include dashes (default true)"},
			Aliases:     []string{"uuidv4"},
			Example:     "uuid",
		},
		{
			Name:        "objectId",
			Category:    "Identifiers",
			Description: "24-character hexadecimal ObjectId (MongoDB style)",
			Example:     "objectId",
		},
		{
			Name:        "randID",
			Category:    "Identifiers",
			Description: "Random ID string",
			Parameters:  map[string]string{"IDType": "hex | dec | alnum", "size": "length (default 16)", "prefix": "prefix string"},
			Aliases:     []string{"randId"},
			Example:     "randID:alnum:12:USR-",
		},
		{
			Name:        "autoIncrement",
			Category:    "Identifiers",
			Description: "Sequential counter per field",
			Parameters:  map[string]string{"start": "initial value (default 1)", "step": "increment step (default 1)"},
			Aliases:     []string{"counter"},
			Example:     "autoIncrement:1000:1",
		},
		{
			Name:        "nanoid",
			Category:    "Identifiers",
			Description: "Compact URL-safe unique ID",
			Parameters:  map[string]string{"size": "length (default 21)"},
			Example:     "nanoid:10",
		},

		// Temporal / Date & Time
		{
			Name:        "date",
			Category:    "Temporal",
			Description: "Formatted date string",
			Parameters:  map[string]string{"valueFormat": "format layout", "dateType": "past | future | all", "dataRange": "years (default 5)", "start": "start date", "stop": "stop date"},
			Example:     "date:2006-01-02:past:3",
		},
		{
			Name:        "isoDate",
			Category:    "Temporal",
			Description: "ISO 8601 / RFC3339 date-time",
			Parameters:  map[string]string{"dateType": "past | future | all", "dataRange": "years", "dateOnly": "true for YYYY-MM-DD"},
			Example:     "isoDate:past:2:false",
		},
		{
			Name:        "timestamp",
			Category:    "Temporal",
			Description: "Unix epoch timestamp",
			Parameters:  map[string]string{"unit": "s | ms", "dateType": "past | future | all", "dataRange": "years"},
			Aliases:     []string{"unix"},
			Example:     "timestamp:s:past:1",
		},
		{
			Name:        "time",
			Category:    "Temporal",
			Description: "Time of day (HH:MM:SS)",
			Parameters:  map[string]string{"valueFormat": "time layout (default 15:04:05)"},
			Example:     "time",
		},
		{
			Name:        "age",
			Category:    "Temporal",
			Description: "Age integer",
			Parameters:  map[string]string{"min": "minimum age (default 18)", "max": "maximum age (default 80)"},
			Example:     "age:20:45",
		},

		// Text & Web & Media
		{
			Name:        "word",
			Category:    "Text & Media",
			Description: "One or more random words",
			Parameters:  map[string]string{"count": "word count (default 1)"},
			Aliases:     []string{"words"},
			Example:     "word:3",
		},
		{
			Name:        "sentence",
			Category:    "Text & Media",
			Description: "Random sentence",
			Parameters:  map[string]string{"words": "approximate word count (default 6)"},
			Example:     "sentence:8",
		},
		{
			Name:        "paragraph",
			Category:    "Text & Media",
			Description: "Paragraph of text",
			Parameters:  map[string]string{"sentences": "sentence count (default 3)"},
			Example:     "paragraph:2",
		},
		{
			Name:        "text",
			Category:    "Text & Media",
			Description: "Text block constrained by characters",
			Parameters:  map[string]string{"maxChars": "maximum characters (default 200)"},
			Aliases:     []string{"lorem"},
			Example:     "text:150",
		},
		{
			Name:        "slug",
			Category:    "Text & Media",
			Description: "URL slug from text or field reference",
			Parameters:  map[string]string{"value": "source text or '__field'", "separator": "separator (default '-')"},
			Example:     "slug:__name",
		},
		{
			Name:        "template",
			Category:    "Text & Media",
			Description: "Interpolates values from current record",
			Parameters:  map[string]string{"pattern": "pattern with {field_name}", "default": "fallback value"},
			Aliases:     []string{"format"},
			Example:     "template:Hello {name} <{email}>",
		},
		{
			Name:        "pattern",
			Category:    "Text & Media",
			Description: "Fills a character mask (#=digit, ?=lower, !=upper, *=alnum)",
			Parameters:  map[string]string{"mask": "mask pattern (e.g. 'PRD-####-!!')"},
			Aliases:     []string{"mask"},
			Example:     "pattern:PRD-####-!!",
		},
		{
			Name:        "color",
			Category:    "Text & Media",
			Description: "Random color",
			Parameters:  map[string]string{"valueFormat": "hex | rgb | name (default hex)"},
			Example:     "color:hex",
		},
		{
			Name:        "imageUrl",
			Category:    "Text & Media",
			Description: "Placeholder image URL",
			Parameters:  map[string]string{"width": "width in px (default 640)", "height": "height in px (default 480)"},
			Aliases:     []string{"avatar"},
			Example:     "imageUrl:300:300",
		},
		{
			Name:        "url",
			Category:    "Text & Media",
			Description: "Random website URL",
			Example:     "url",
		},
		{
			Name:        "domain",
			Category:    "Text & Media",
			Description: "Domain name",
			Example:     "domain",
		},
		{
			Name:        "ipv4",
			Category:    "Text & Media",
			Description: "IPv4 address",
			Example:     "ipv4",
		},
		{
			Name:        "ipv6",
			Category:    "Text & Media",
			Description: "IPv6 address",
			Example:     "ipv6",
		},
		{
			Name:        "macAddress",
			Category:    "Text & Media",
			Description: "MAC network address",
			Example:     "macAddress",
		},
		{
			Name:        "userAgent",
			Category:    "Text & Media",
			Description: "Browser user agent string",
			Example:     "userAgent",
		},
		{
			Name:        "fileName",
			Category:    "Text & Media",
			Description: "Random file name with extension",
			Parameters:  map[string]string{"extension": "custom extension (e.g. 'pdf')"},
			Example:     "fileName:pdf",
		},
		{
			Name:        "mimeType",
			Category:    "Text & Media",
			Description: "MIME type header",
			Example:     "mimeType",
		},

		// Sequences & Choice
		{
			Name:        "choice",
			Category:    "Lists & Sequences",
			Description: "Pick one item from options",
			Parameters:  map[string]string{"data": "list of options", "repeat": "allow repeat between records"},
			Aliases:     []string{"choise"},
			Example:     "choice:Option A:Option B:Option C",
		},
		{
			Name:        "chooseSeveral",
			Category:    "Lists & Sequences",
			Description: "Pick multiple items from options",
			Parameters:  map[string]string{"data": "list of options", "minValue": "min count", "maxValue": "max count", "repeat": "allow repetition"},
			Aliases:     []string{"choiceAny", "choiseAny", "sample"},
			Example:     "chooseSeveral:2:true:Apple:Banana:Orange:Grape",
		},
		{
			Name:        "sequence",
			Category:    "Lists & Sequences",
			Description: "Cycle sequentially through items across rows",
			Parameters:  map[string]string{"data": "list of options"},
			Example:     "sequence:Pending:In Progress:Completed",
		},
		{
			Name:        "numericSequence",
			Category:    "Lists & Sequences",
			Description: "Arithmetic progression array",
			Parameters:  map[string]string{"start": "start number", "stop": "stop number", "step": "step"},
			Example:     "numericSequence:0:10:2",
		},
		{
			Name:        "randomSequence",
			Category:    "Lists & Sequences",
			Description: "Random contiguous subslice of items",
			Parameters:  map[string]string{"data": "list of options", "size": "slice size"},
			Example:     "randomSequence:2:Red:Green:Blue:Yellow",
		},
		{
			Name:        "shuffle",
			Category:    "Lists & Sequences",
			Description: "Returns all items shuffled",
			Parameters:  map[string]string{"data": "list of options"},
			Example:     "shuffle:1:2:3:4:5",
		},

		// Nested structures
		{
			Name:        "object",
			Category:    "Structures",
			Description: "Nested JSON object with sub-field specs",
			Parameters:  map[string]string{"fields": "map of field names to specs"},
			Aliases:     []string{"nested"},
			Example:     `{"method": "object", "fields": {"city": "city", "street": "street"}}`,
		},
		{
			Name:        "array",
			Category:    "Structures",
			Description: "Array of items generated by an 'of' specification",
			Parameters:  map[string]string{"of": "item spec", "min": "minimum items", "max": "maximum items", "size": "fixed size"},
			Aliases:     []string{"list"},
			Example:     `{"method": "array", "of": "word", "min": 2, "max": 5}`,
		},
	}

	transforms := []TransformInfo{
		{Name: "upper", Category: "Text", Description: "Convert text to uppercase", Example: "upper"},
		{Name: "lower", Category: "Text", Description: "Convert text to lowercase", Example: "lower"},
		{Name: "title", Category: "Text", Description: "Convert text to Title Case", Example: "title"},
		{Name: "capitalize", Category: "Text", Description: "Capitalize first character", Example: "capitalize"},
		{Name: "trim", Category: "Text", Description: "Trim leading and trailing whitespace", Example: "trim"},
		{Name: "prefix", Category: "Text", Description: "Add prefix to value", Parameters: map[string]string{"text": "prefix string"}, Example: `{"method": "prefix", "text": "ID-"}`},
		{Name: "suffix", Category: "Text", Description: "Add suffix to value", Parameters: map[string]string{"text": "suffix string"}, Example: `{"method": "suffix", "text": " USD"}`},
		{Name: "replace", Category: "Text", Description: "Replace substrings", Parameters: map[string]string{"old": "target", "new": "replacement", "regex": "bool"}, Example: `{"method": "replace", "old": " ", "new": "_"}`},
		{Name: "truncate", Category: "Text", Description: "Truncate to max length", Parameters: map[string]string{"length": "max length", "ellipsis": "suffix string"}, Example: `{"method": "truncate", "length": 15}`},
		{Name: "pad", Category: "Text", Description: "Pad string to target length", Parameters: map[string]string{"length": "target length", "char": "pad char", "side": "left|right"}, Example: `{"method": "pad", "length": 8, "char": "0"}`},
		{Name: "hide", Category: "Text", Description: "Mask part of string (for sensitive data)", Parameters: map[string]string{"keep": "unmasked trailing chars", "char": "mask character"}, Example: `{"method": "hide", "keep": 4}`},
		{Name: "slug", Category: "Text", Description: "Transform to URL-safe slug", Parameters: map[string]string{"separator": "separator char"}, Example: "slug"},
		{Name: "round", Category: "Number", Description: "Round number to decimal places", Parameters: map[string]string{"digits": "decimal places (default 2)"}, Example: `{"method": "round", "digits": 2}`},
		{Name: "floor", Category: "Number", Description: "Round down to integer", Example: "floor"},
		{Name: "ceil", Category: "Number", Description: "Round up to integer", Example: "ceil"},
		{Name: "abs", Category: "Number", Description: "Absolute value", Example: "abs"},
		{Name: "multiply", Category: "Number", Description: "Multiply number by factor", Parameters: map[string]string{"factor": "multiplier"}, Example: `{"method": "multiply", "factor": 1.1}`},
		{Name: "currency", Category: "Number", Description: "Format number as currency", Parameters: map[string]string{"prefix": "currency symbol", "brSeparator": "bool", "digits": "decimal places"}, Example: "currency"},
		{Name: "toInt", Category: "Number", Description: "Cast to integer", Example: "toInt"},
		{Name: "toFloat", Category: "Number", Description: "Cast to float", Example: "toFloat"},
		{Name: "toString", Category: "Number", Description: "Cast to string", Example: "toString"},
		{Name: "toBool", Category: "Number", Description: "Cast to boolean", Example: "toBool"},
		{Name: "dateFormat", Category: "Date", Description: "Reformat date string", Parameters: map[string]string{"source": "input layout", "target": "output layout"}, Example: `{"method": "dateFormat", "source": "2006-01-02", "target": "02/01/2006"}`},
		{Name: "join", Category: "List", Description: "Join array elements with separator", Parameters: map[string]string{"separator": "separator string"}, Example: `{"method": "join", "separator": ", "}`},
		{Name: "split", Category: "List", Description: "Split string into array", Parameters: map[string]string{"separator": "separator string"}, Example: `{"method": "split", "separator": ","}`},
		{Name: "unique", Category: "List", Description: "Deduplicate list elements", Example: "unique"},
		{Name: "sort", Category: "List", Description: "Sort array", Parameters: map[string]string{"reverse": "bool"}, Example: "sort"},
		{Name: "length", Category: "List", Description: "Length / item count of value", Example: "length"},
		{Name: "jsonString", Category: "General", Description: "Serialize to JSON string", Example: "jsonString"},
	}

	return map[string]interface{}{
		"generators": generators,
		"transforms": transforms,
		"version":    "2.0.0",
	}
}
