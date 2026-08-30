package generate

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ApplyTransforms executes a series of transform steps on a generated value
func ApplyTransforms(val interface{}, steps []TransformStep) (interface{}, error) {
	current := val
	for _, step := range steps {
		res, err := ApplyTransform(current, step.Method, step.Params)
		if err != nil {
			return nil, err
		}
		current = res
	}
	return current, nil
}

// ApplyTransform executes a single transform method
func ApplyTransform(val interface{}, method string, params map[string]interface{}) (interface{}, error) {
	if val == nil {
		return nil, nil
	}

	switch strings.ToLower(method) {
	// Text transforms
	case "upper", "uppercase", "maiusculo":
		return strings.ToUpper(fmt.Sprintf("%v", val)), nil

	case "lower", "lowercase", "minusculo":
		return strings.ToLower(fmt.Sprintf("%v", val)), nil

	case "title", "titlecase":
		str := fmt.Sprintf("%v", val)
		return strings.Title(strings.ToLower(str)), nil

	case "capitalize", "capitaliza":
		str := fmt.Sprintf("%v", val)
		if len(str) == 0 {
			return str, nil
		}
		runes := []rune(str)
		runes[0] = unicode.ToUpper(runes[0])
		return string(runes), nil

	case "trim", "strip":
		return strings.TrimSpace(fmt.Sprintf("%v", val)), nil

	case "prefix":
		text := ParseStringParam(params, nil, 0, "text", "")
		return fmt.Sprintf("%s%v", text, val), nil

	case "suffix":
		text := ParseStringParam(params, nil, 0, "text", "")
		return fmt.Sprintf("%v%s", val, text), nil

	case "replace":
		str := fmt.Sprintf("%v", val)
		oldStr := ParseStringParam(params, nil, 0, "old", "")
		newStr := ParseStringParam(params, nil, 1, "new", "")
		isRegex := ParseBoolParam(params, nil, 2, "regex", false)
		if isRegex {
			re, err := regexp.Compile(oldStr)
			if err != nil {
				return nil, err
			}
			return re.ReplaceAllString(str, newStr), nil
		}
		return strings.ReplaceAll(str, oldStr, newStr), nil

	case "truncate":
		str := fmt.Sprintf("%v", val)
		maxLen := ParseIntParam(params, nil, 0, "length", 20)
		ellipsis := ParseStringParam(params, nil, 1, "ellipsis", "...")
		if len(str) > maxLen {
			if maxLen > len(ellipsis) {
				return str[:maxLen-len(ellipsis)] + ellipsis, nil
			}
			return str[:maxLen], nil
		}
		return str, nil

	case "pad":
		str := fmt.Sprintf("%v", val)
		length := ParseIntParam(params, nil, 0, "length", 10)
		char := ParseStringParam(params, nil, 1, "char", "0")
		side := ParseStringParam(params, nil, 2, "side", "left")
		if len(char) == 0 {
			char = " "
		}
		if len(str) >= length {
			return str, nil
		}
		repeatCount := (length - len(str)) / len(char)
		padStr := strings.Repeat(char, repeatCount+1)[:length-len(str)]
		if strings.ToLower(side) == "right" {
			return str + padStr, nil
		}
		return padStr + str, nil

	case "hide", "maskvalue":
		str := fmt.Sprintf("%v", val)
		keep := ParseIntParam(params, nil, 0, "keep", 4)
		char := ParseStringParam(params, nil, 1, "char", "*")
		if len(char) == 0 {
			char = "*"
		}
		if len(str) <= keep {
			return str, nil
		}
		hiddenLen := len(str) - keep
		return strings.Repeat(char, hiddenLen) + str[hiddenLen:], nil

	case "slug":
		sep := ParseStringParam(params, nil, 0, "separator", "-")
		return Slugify(fmt.Sprintf("%v", val), sep), nil

	// Numeric transforms
	case "round":
		digits := ParseIntParam(params, nil, 0, "digits", 2)
		f := toFloat(val)
		pow := math.Pow(10, float64(digits))
		return math.Round(f*pow) / pow, nil

	case "floor":
		return int(math.Floor(toFloat(val))), nil

	case "ceil":
		return int(math.Ceil(toFloat(val))), nil

	case "abs":
		return math.Abs(toFloat(val)), nil

	case "multiply":
		factor := ParseFloatParam(params, nil, 0, "factor", 1.0)
		return toFloat(val) * factor, nil

	case "currency", "money":
		prefix := ParseStringParam(params, nil, 0, "prefix", "R$ ")
		brSep := ParseBoolParam(params, nil, 1, "brSeparator", true)
		digits := ParseIntParam(params, nil, 2, "digits", 2)

		num := toFloat(val)
		formatted := fmt.Sprintf("%.*f", digits, num)
		if brSep {
			parts := strings.Split(formatted, ".")
			intPart := parts[0]
			decPart := ""
			if len(parts) > 1 {
				decPart = parts[1]
			}

			// add thousands separator
			var b strings.Builder
			n := len(intPart)
			for i, r := range intPart {
				if i > 0 && (n-i)%3 == 0 && r != '-' {
					b.WriteRune('.')
				}
				b.WriteRune(r)
			}
			if digits > 0 {
				return fmt.Sprintf("%s%s,%s", prefix, b.String(), decPart), nil
			}
			return fmt.Sprintf("%s%s", prefix, b.String()), nil
		}
		return fmt.Sprintf("%s%s", prefix, formatted), nil

	case "toint", "int":
		return int(toFloat(val)), nil

	case "tofloat", "float":
		return toFloat(val), nil

	case "tostring", "str":
		return fmt.Sprintf("%v", val), nil

	case "tobool", "bool":
		switch v := val.(type) {
		case bool:
			return v, nil
		case string:
			l := strings.ToLower(strings.TrimSpace(v))
			return l == "true" || l == "1" || l == "yes" || l == "y" || l == "t", nil
		case int, int64, float64:
			return toFloat(val) != 0, nil
		}
		return false, nil

	// Date and list transforms
	case "dateformat":
		sourceLayout := normalizeDateFormat(ParseStringParam(params, nil, 0, "source", "2006-01-02 15:04:05"))
		targetLayout := normalizeDateFormat(ParseStringParam(params, nil, 1, "target", "2006-01-02"))
		t, err := time.Parse(sourceLayout, fmt.Sprintf("%v", val))
		if err != nil {
			return val, nil
		}
		return t.Format(targetLayout), nil

	case "join":
		sep := ParseStringParam(params, nil, 0, "separator", ", ")
		if slice, ok := val.([]interface{}); ok {
			parts := make([]string, len(slice))
			for i, item := range slice {
				parts[i] = fmt.Sprintf("%v", item)
			}
			return strings.Join(parts, sep), nil
		}
		if sliceStr, ok := val.([]string); ok {
			return strings.Join(sliceStr, sep), nil
		}
		return fmt.Sprintf("%v", val), nil

	case "split":
		sep := ParseStringParam(params, nil, 0, "separator", ",")
		str := fmt.Sprintf("%v", val)
		parts := strings.Split(str, sep)
		res := make([]interface{}, len(parts))
		for i, p := range parts {
			res[i] = strings.TrimSpace(p)
		}
		return res, nil

	case "unique":
		if slice, ok := val.([]interface{}); ok {
			seen := make(map[string]bool)
			var res []interface{}
			for _, item := range slice {
				key := fmt.Sprintf("%v", item)
				if !seen[key] {
					seen[key] = true
					res = append(res, item)
				}
			}
			return res, nil
		}
		return val, nil

	case "sort":
		if slice, ok := val.([]interface{}); ok {
			reverse := ParseBoolParam(params, nil, 0, "reverse", false)
			res := make([]interface{}, len(slice))
			copy(res, slice)
			sort.Slice(res, func(i, j int) bool {
				s1 := fmt.Sprintf("%v", res[i])
				s2 := fmt.Sprintf("%v", res[j])
				if reverse {
					return s1 > s2
				}
				return s1 < s2
			})
			return res, nil
		}
		return val, nil

	case "length", "count":
		switch v := val.(type) {
		case string:
			return len(v), nil
		case []interface{}:
			return len(v), nil
		case []string:
			return len(v), nil
		case map[string]interface{}:
			return len(v), nil
		}
		return len(fmt.Sprintf("%v", val)), nil

	case "jsonstring":
		b, err := json.Marshal(val)
		if err != nil {
			return nil, err
		}
		return string(b), nil
	}

	return val, nil
}

func toFloat(val interface{}) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		clean := strings.ReplaceAll(v, "R$", "")
		clean = strings.ReplaceAll(clean, "$", "")
		clean = strings.ReplaceAll(clean, " ", "")
		clean = strings.ReplaceAll(clean, ",", ".")
		if parsed, err := strconv.ParseFloat(clean, 64); err == nil {
			return parsed
		}
	}
	return 0.0
}
