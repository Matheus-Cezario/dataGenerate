package generate

import (
	"crypto/rand"
	"fmt"
	"math"
	"strings"
)

const (
	hexChars   = "0123456789abcdef"
	decChars   = "0123456789"
	alnumChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	nanoChars  = "useandom-26T1983_40STFnveciglhO59XRDyAkZpqtM"
)

// GenerateNumber generates a random number (int or float) within a range
func GenerateNumber(ctx *Context, params map[string]interface{}, rawArgs []string) interface{} {
	start := ParseFloatParam(params, rawArgs, 0, "start", 0.0)
	// check if min alias was used
	if _, ok := params["min"]; ok {
		start = ParseFloatParam(params, rawArgs, 0, "min", start)
	}

	stop := ParseFloatParam(params, rawArgs, 1, "stop", 100.0)
	if _, ok := params["max"]; ok {
		stop = ParseFloatParam(params, rawArgs, 1, "max", stop)
	}

	numberType := ParseStringParam(params, rawArgs, 2, "numberType", "int")
	precision := ParseIntParam(params, rawArgs, 3, "precision", 2)
	step := ParseFloatParam(params, rawArgs, 4, "step", 0.0)

	if start > stop {
		start, stop = stop, start
	}

	val := start + ctx.RNG.Float64()*(stop-start)
	if step > 0 {
		val = start + math.Round((val-start)/step)*step
		if val > stop {
			val = stop
		}
		if val < start {
			val = start
		}
	}

	if strings.ToLower(numberType) == "float" || strings.ToLower(numberType) == "decimal" {
		pow := math.Pow(10, float64(precision))
		return math.Round(val*pow) / pow
	}

	return int(math.Round(val))
}

// GenerateInteger generates a random integer
func GenerateInteger(ctx *Context, params map[string]interface{}, rawArgs []string) int {
	start := ParseIntParam(params, rawArgs, 0, "start", 0)
	if _, ok := params["min"]; ok {
		start = ParseIntParam(params, rawArgs, 0, "min", start)
	}
	stop := ParseIntParam(params, rawArgs, 1, "stop", 100)
	if _, ok := params["max"]; ok {
		stop = ParseIntParam(params, rawArgs, 1, "max", stop)
	}
	step := ParseIntParam(params, rawArgs, 2, "step", 1)
	if step <= 0 {
		step = 1
	}

	if start > stop {
		start, stop = stop, start
	}

	diff := (stop - start) / step
	if diff <= 0 {
		return start
	}

	offset := ctx.RNG.Intn(diff+1) * step
	return start + offset
}

// GenerateFloat generates a random floating point number
func GenerateFloat(ctx *Context, params map[string]interface{}, rawArgs []string) float64 {
	start := ParseFloatParam(params, rawArgs, 0, "start", 0.0)
	stop := ParseFloatParam(params, rawArgs, 1, "stop", 100.0)
	precision := ParseIntParam(params, rawArgs, 2, "precision", 2)

	if start > stop {
		start, stop = stop, start
	}

	val := start + ctx.RNG.Float64()*(stop-start)
	pow := math.Pow(10, float64(precision))
	return math.Round(val*pow) / pow
}

// GenerateBoolean generates a random boolean with a given probability of being true
func GenerateBoolean(ctx *Context, params map[string]interface{}, rawArgs []string) bool {
	chance := ParseFloatParam(params, rawArgs, 0, "chance", 0.5)
	return ctx.RNG.Float64() < chance
}

// GenerateConstant returns a fixed constant value
func GenerateConstant(params map[string]interface{}, rawArgs []string) interface{} {
	if val, ok := params["value"]; ok {
		return val
	}
	if len(rawArgs) > 0 {
		return rawArgs[0]
	}
	return nil
}

// GenerateUUID generates a UUID v4
func GenerateUUID(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	upper := ParseBoolParam(params, rawArgs, 0, "upper", false)
	dashes := ParseBoolParam(params, rawArgs, 1, "dashes", true)

	var u [16]byte
	_, _ = rand.Read(u[:])
	// Set UUID version 4
	u[6] = (u[6] & 0x0f) | 0x40
	// Set variant
	u[8] = (u[8] & 0x3f) | 0x80

	var s string
	if dashes {
		s = fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", u[0:4], u[4:6], u[6:8], u[8:10], u[10:16])
	} else {
		s = fmt.Sprintf("%08x%04x%04x%04x%012x", u[0:4], u[4:6], u[6:8], u[8:10], u[10:16])
	}

	if upper {
		return strings.ToUpper(s)
	}
	return s
}

// GenerateObjectId generates a 24-character hexadecimal ObjectId (MongoDB style)
func GenerateObjectId(ctx *Context) string {
	b := make([]byte, 24)
	for i := range b {
		b[i] = hexChars[ctx.RNG.Intn(len(hexChars))]
	}
	return string(b)
}

// GenerateRandID generates a random alphanumeric/hex/decimal ID
func GenerateRandID(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	idType := ParseStringParam(params, rawArgs, 0, "IDType", "hex")
	size := ParseIntParam(params, rawArgs, 1, "size", 16)
	prefix := ParseStringParam(params, rawArgs, 2, "prefix", "")

	if size < 1 {
		size = 1
	}

	var alphabet string
	switch strings.ToLower(idType) {
	case "dec", "decimal", "numeric":
		alphabet = decChars
	case "alnum", "alphanumeric":
		alphabet = alnumChars
	default:
		alphabet = hexChars
	}

	b := make([]byte, size)
	for i := range b {
		b[i] = alphabet[ctx.RNG.Intn(len(alphabet))]
	}

	return prefix + string(b)
}

// GenerateAutoIncrement generates an incrementing sequence counter
func GenerateAutoIncrement(ctx *Context, params map[string]interface{}, rawArgs []string) int {
	start := ParseIntParam(params, rawArgs, 0, "start", 1)
	step := ParseIntParam(params, rawArgs, 1, "step", 1)

	fieldKey := ctx.FieldName
	current, exists := ctx.Counters[fieldKey]
	if !exists {
		current = start
	} else {
		current += step
	}
	ctx.Counters[fieldKey] = current
	return current
}

// GenerateNanoID generates a compact unique ID
func GenerateNanoID(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	size := ParseIntParam(params, rawArgs, 0, "size", 21)
	if size < 1 {
		size = 21
	}
	b := make([]byte, size)
	for i := range b {
		b[i] = nanoChars[ctx.RNG.Intn(len(nanoChars))]
	}
	return string(b)
}
