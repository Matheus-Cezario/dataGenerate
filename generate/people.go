package generate

import (
	"fmt"
	"strings"
)

// GenerateHumanName generates a full name or specific part based on gender and format
func GenerateHumanName(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	gender := ParseStringParam(params, rawArgs, 0, "gender", "")
	if gender == "" {
		gender = ParseStringParam(params, rawArgs, 1, "gender", "all")
	}
	format := ParseStringParam(params, rawArgs, 2, "valueFormat", "full")

	// resolve reference in gender if any
	if strings.HasPrefix(gender, "__") {
		refField := strings.TrimPrefix(gender, "__")
		if refVal, ok := ctx.Row[refField]; ok {
			gender = fmt.Sprintf("%v", refVal)
		}
	}

	var firstName string
	switch strings.ToLower(gender) {
	case "m", "male", "masculino", "homem":
		firstName = MascNames[ctx.RNG.Intn(len(MascNames))]
	case "f", "female", "feminino", "mulher":
		firstName = FemNames[ctx.RNG.Intn(len(FemNames))]
	default:
		if ctx.RNG.Float32() > 0.5 {
			firstName = MascNames[ctx.RNG.Intn(len(MascNames))]
		} else {
			firstName = FemNames[ctx.RNG.Intn(len(FemNames))]
		}
	}

	lastName := Surnames[ctx.RNG.Intn(len(Surnames))]
	secondLastName := Surnames[ctx.RNG.Intn(len(Surnames))]

	switch strings.ToLower(format) {
	case "first", "primeiro":
		return firstName
	case "last", "sobrenome":
		return lastName
	default:
		if ctx.RNG.Float32() > 0.4 && secondLastName != lastName {
			return fmt.Sprintf("%s %s %s", firstName, lastName, secondLastName)
		}
		return fmt.Sprintf("%s %s", firstName, lastName)
	}
}

// GenerateFirstName generates a first name
func GenerateFirstName(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	return GenerateHumanName(ctx, params, append(rawArgs, "first"))
}

// GenerateLastName generates a surname
func GenerateLastName(ctx *Context) string {
	return Surnames[ctx.RNG.Intn(len(Surnames))]
}

// GenerateEmail generates an email address, optionally based on a name or specific domain
func GenerateEmail(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	nameRef := ParseStringParam(params, rawArgs, 0, "name", "")
	domain := ParseStringParam(params, rawArgs, 1, "domain", "")

	if domain == "" {
		domain = EmailDomains[ctx.RNG.Intn(len(EmailDomains))]
	}

	var localPart string
	if nameRef != "" {
		if strings.HasPrefix(nameRef, "__") {
			field := strings.TrimPrefix(nameRef, "__")
			if val, ok := ctx.Row[field]; ok {
				localPart = Slugify(fmt.Sprintf("%v", val), ".")
			}
		} else if val, ok := ctx.Row[nameRef]; ok {
			localPart = Slugify(fmt.Sprintf("%v", val), ".")
		} else {
			localPart = Slugify(nameRef, ".")
		}
	}

	if localPart == "" {
		first := MascNames[ctx.RNG.Intn(len(MascNames))]
		if ctx.RNG.Float32() > 0.5 {
			first = FemNames[ctx.RNG.Intn(len(FemNames))]
		}
		last := Surnames[ctx.RNG.Intn(len(Surnames))]
		num := ctx.RNG.Intn(999) + 1
		localPart = Slugify(fmt.Sprintf("%s.%s%d", first, last, num), ".")
	}

	return fmt.Sprintf("%s@%s", localPart, domain)
}

// GenerateUsername generates a username
func GenerateUsername(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	nameRef := ParseStringParam(params, rawArgs, 0, "name", "")
	if nameRef != "" {
		if strings.HasPrefix(nameRef, "__") {
			nameRef = strings.TrimPrefix(nameRef, "__")
		}
		if val, ok := ctx.Row[nameRef]; ok {
			return Slugify(fmt.Sprintf("%v_%d", val, ctx.RNG.Intn(99)), "_")
		}
	}

	first := MascNames[ctx.RNG.Intn(len(MascNames))]
	if ctx.RNG.Float32() > 0.5 {
		first = FemNames[ctx.RNG.Intn(len(FemNames))]
	}
	suffixes := []string{"_dev", "_tech", "_br", "_official", "99", "123", "_x", "_pro"}
	suffix := suffixes[ctx.RNG.Intn(len(suffixes))]
	return Slugify(fmt.Sprintf("%s%s", first, suffix), "_")
}

// GeneratePassword generates a secure random password
func GeneratePassword(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	length := ParseIntParam(params, rawArgs, 0, "length", 12)
	if length < 4 {
		length = 4
	}
	special := ParseBoolParam(params, rawArgs, 1, "special", true)

	lowerChars := "abcdefghijklmnopqrstuvwxyz"
	upperChars := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digitChars := "0123456789"
	specialChars := "!@#$%^&*()-_=+[]{}<>?"

	allChars := lowerChars + upperChars + digitChars
	if special {
		allChars += specialChars
	}

	b := make([]byte, length)
	b[0] = lowerChars[ctx.RNG.Intn(len(lowerChars))]
	b[1] = upperChars[ctx.RNG.Intn(len(upperChars))]
	b[2] = digitChars[ctx.RNG.Intn(len(digitChars))]
	startIdx := 3
	if special {
		b[3] = specialChars[ctx.RNG.Intn(len(specialChars))]
		startIdx = 4
	}

	for i := startIdx; i < length; i++ {
		b[i] = allChars[ctx.RNG.Intn(len(allChars))]
	}

	// Shuffle password characters
	ctx.RNG.Shuffle(len(b), func(i, j int) {
		b[i], b[j] = b[j], b[i]
	})

	return string(b)
}

// GeneratePhone generates a phone number (Brazilian or International)
func GeneratePhone(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	format := ParseStringParam(params, rawArgs, 0, "format", "br")

	switch strings.ToLower(format) {
	case "us", "international", "int":
		return fmt.Sprintf("+1 (%03d) %03d-%04d",
			ctx.RNG.Intn(800)+200,
			ctx.RNG.Intn(900)+100,
			ctx.RNG.Intn(9000)+1000)
	default:
		// Brazilian DDD
		ddds := []int{11, 12, 13, 14, 15, 16, 17, 18, 19, 21, 22, 24, 27, 28, 31, 32, 33, 34, 35, 41, 47, 48, 51, 61, 62, 71, 81, 85, 91, 92}
		ddd := ddds[ctx.RNG.Intn(len(ddds))]
		part1 := ctx.RNG.Intn(9000) + 1000
		part2 := ctx.RNG.Intn(9000) + 1000
		return fmt.Sprintf("(%02d) 9%04d-%04d", ddd, part1, part2)
	}
}

// GenerateCPF generates a valid Brazilian CPF with correct verification digits
func GenerateCPF(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	formatted := ParseBoolParam(params, rawArgs, 0, "formatted", true)

	digits := make([]int, 9)
	for i := 0; i < 9; i++ {
		digits[i] = ctx.RNG.Intn(10)
	}

	// First verification digit
	sum1 := 0
	for i := 0; i < 9; i++ {
		sum1 += digits[i] * (10 - i)
	}
	d1 := 11 - (sum1 % 11)
	if d1 >= 10 {
		d1 = 0
	}
	digits = append(digits, d1)

	// Second verification digit
	sum2 := 0
	for i := 0; i < 10; i++ {
		sum2 += digits[i] * (11 - i)
	}
	d2 := 11 - (sum2 % 11)
	if d2 >= 10 {
		d2 = 0
	}
	digits = append(digits, d2)

	if formatted {
		return fmt.Sprintf("%d%d%d.%d%d%d.%d%d%d-%d%d",
			digits[0], digits[1], digits[2],
			digits[3], digits[4], digits[5],
			digits[6], digits[7], digits[8],
			digits[9], digits[10])
	}
	return fmt.Sprintf("%d%d%d%d%d%d%d%d%d%d%d",
		digits[0], digits[1], digits[2], digits[3], digits[4],
		digits[5], digits[6], digits[7], digits[8], digits[9], digits[10])
}

// GenerateCNPJ generates a valid Brazilian CNPJ with correct check digits
func GenerateCNPJ(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	formatted := ParseBoolParam(params, rawArgs, 0, "formatted", true)

	digits := make([]int, 12)
	for i := 0; i < 8; i++ {
		digits[i] = ctx.RNG.Intn(10)
	}
	// Branch: default 0001
	digits[8] = 0
	digits[9] = 0
	digits[10] = 0
	digits[11] = 1

	// First verification digit
	weights1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum1 := 0
	for i := 0; i < 12; i++ {
		sum1 += digits[i] * weights1[i]
	}
	d1 := 11 - (sum1 % 11)
	if d1 >= 10 {
		d1 = 0
	}
	digits = append(digits, d1)

	// Second verification digit
	weights2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum2 := 0
	for i := 0; i < 13; i++ {
		sum2 += digits[i] * weights2[i]
	}
	d2 := 11 - (sum2 % 11)
	if d2 >= 10 {
		d2 = 0
	}
	digits = append(digits, d2)

	if formatted {
		return fmt.Sprintf("%d%d.%d%d%d.%d%d%d/%d%d%d%d-%d%d",
			digits[0], digits[1], digits[2], digits[3], digits[4],
			digits[5], digits[6], digits[7], digits[8], digits[9],
			digits[10], digits[11], digits[12], digits[13])
	}
	return fmt.Sprintf("%d%d%d%d%d%d%d%d%d%d%d%d%d%d",
		digits[0], digits[1], digits[2], digits[3], digits[4], digits[5],
		digits[6], digits[7], digits[8], digits[9], digits[10], digits[11], digits[12], digits[13])
}

// GenerateRG generates a Brazilian Identity Document (RG)
func GenerateRG(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	formatted := ParseBoolParam(params, rawArgs, 0, "formatted", true)
	d := make([]int, 9)
	for i := 0; i < 9; i++ {
		d[i] = ctx.RNG.Intn(10)
	}
	if formatted {
		return fmt.Sprintf("%d%d.%d%d%d.%d%d%d-%d", d[0], d[1], d[2], d[3], d[4], d[5], d[6], d[7], d[8])
	}
	return fmt.Sprintf("%d%d%d%d%d%d%d%d%d", d[0], d[1], d[2], d[3], d[4], d[5], d[6], d[7], d[8])
}
