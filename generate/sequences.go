package generate

import (
	"strconv"
	"strings"
)

// extractDataList extracts a slice of string items from params or rawArgs
func extractDataList(ctx *Context, params map[string]interface{}, rawArgs []string, skipArgs int) []interface{} {
	if val, ok := params["data"]; ok && val != nil {
		switch v := val.(type) {
		case []interface{}:
			return v
		case []string:
			res := make([]interface{}, len(v))
			for i, item := range v {
				res[i] = item
			}
			return res
		case string:
			if strings.HasPrefix(v, "__") {
				refKey := strings.TrimPrefix(v, "__")
				if refVal, exists := ctx.Row[refKey]; exists {
					if slice, ok := refVal.([]interface{}); ok {
						return slice
					}
					if sliceStr, ok := refVal.([]string); ok {
						res := make([]interface{}, len(sliceStr))
						for i, item := range sliceStr {
							res[i] = item
						}
						return res
					}
				}
			}
			parts := strings.Split(v, ",")
			res := make([]interface{}, len(parts))
			for i, p := range parts {
				res[i] = strings.TrimSpace(p)
			}
			return res
		}
	}

	if len(rawArgs) > skipArgs {
		res := make([]interface{}, len(rawArgs)-skipArgs)
		for i, arg := range rawArgs[skipArgs:] {
			res[i] = strings.TrimSpace(strings.ReplaceAll(arg, "\r", ""))
		}
		return res
	}

	return nil
}

// GenerateChoice picks a single item from a list
func GenerateChoice(ctx *Context, params map[string]interface{}, rawArgs []string) interface{} {
	list := extractDataList(ctx, params, rawArgs, 0)
	if len(list) == 0 {
		return "No data"
	}

	// Handle weights if provided in params
	if weightsRaw, ok := params["weights"]; ok && weightsRaw != nil {
		if weightsList, ok := weightsRaw.([]interface{}); ok && len(weightsList) == len(list) {
			totalWeight := 0.0
			weights := make([]float64, len(weightsList))
			for i, w := range weightsList {
				switch val := w.(type) {
				case float64:
					weights[i] = val
				case int:
					weights[i] = float64(val)
				}
				totalWeight += weights[i]
			}
			if totalWeight > 0 {
				r := ctx.RNG.Float64() * totalWeight
				cumulative := 0.0
				for i, w := range weights {
					cumulative += w
					if r <= cumulative {
						return list[i]
					}
				}
			}
		}
	}

	idx := ctx.RNG.Intn(len(list))
	return list[idx]
}

// GenerateChooseSeveral picks multiple items from a list
func GenerateChooseSeveral(ctx *Context, params map[string]interface{}, rawArgs []string) []interface{} {
	// check if legacy colon format was used: "choiseAny:r:opt1:opt2" or "choiseAny:3:true:opt1:opt2"
	var list []interface{}
	var count int
	var repeat bool = true

	if len(rawArgs) > 0 {
		firstArg := strings.ToLower(rawArgs[0])
		if firstArg == "r" || firstArg == "rand" || firstArg == "random" {
			// legacy random format
			skip := 1
			if len(rawArgs) > 1 && (strings.ToLower(rawArgs[1]) == "y" || strings.ToLower(rawArgs[1]) == "n" || strings.ToLower(rawArgs[1]) == "true" || strings.ToLower(rawArgs[1]) == "false") {
				repeat = ParseBoolParam(nil, rawArgs, 1, "", true)
				skip = 2
			}
			list = extractDataList(ctx, params, rawArgs, skip)
			if len(list) == 0 {
				return []interface{}{}
			}
			count = ctx.RNG.Intn(len(list)) + 1
		} else if parsedCount, err := strconv.Atoi(firstArg); err == nil {
			skip := 1
			if len(rawArgs) > 1 && (strings.ToLower(rawArgs[1]) == "y" || strings.ToLower(rawArgs[1]) == "n" || strings.ToLower(rawArgs[1]) == "true" || strings.ToLower(rawArgs[1]) == "false") {
				repeat = ParseBoolParam(nil, rawArgs, 1, "", true)
				skip = 2
			}
			list = extractDataList(ctx, params, rawArgs, skip)
			count = parsedCount
		} else {
			list = extractDataList(ctx, params, rawArgs, 0)
		}
	} else {
		list = extractDataList(ctx, params, rawArgs, 0)
	}

	if len(list) == 0 {
		return []interface{}{}
	}

	if count == 0 {
		if _, ok := params["size"]; ok {
			count = ParseIntParam(params, nil, 0, "size", 1)
		} else {
			minVal := ParseIntParam(params, nil, 0, "minValue", 1)
			maxVal := ParseIntParam(params, nil, 0, "maxValue", len(list))
			if minVal > maxVal {
				minVal, maxVal = maxVal, minVal
			}
			count = minVal + ctx.RNG.Intn(maxVal-minVal+1)
		}
	}

	if _, ok := params["repeat"]; ok {
		repeat = ParseBoolParam(params, nil, 0, "repeat", true)
	}

	if !repeat {
		if count > len(list) {
			count = len(list)
		}
		// random sample without replacement
		perm := ctx.RNG.Perm(len(list))
		result := make([]interface{}, count)
		for i := 0; i < count; i++ {
			result[i] = list[perm[i]]
		}
		return result
	}

	result := make([]interface{}, count)
	for i := 0; i < count; i++ {
		result[i] = list[ctx.RNG.Intn(len(list))]
	}
	return result
}

// GenerateSequence cycles sequentially through elements of a list
func GenerateSequence(ctx *Context, params map[string]interface{}, rawArgs []string) interface{} {
	list := extractDataList(ctx, params, rawArgs, 0)
	if len(list) == 0 {
		return nil
	}
	key := ctx.FieldName
	idx := ctx.SeqIndices[key]
	item := list[idx%len(list)]
	ctx.SeqIndices[key] = idx + 1
	return item
}

// GenerateNumericSequence generates an arithmetic progression slice
func GenerateNumericSequence(ctx *Context, params map[string]interface{}, rawArgs []string) []int {
	start := ParseIntParam(params, rawArgs, 0, "start", 0)
	stop := ParseIntParam(params, rawArgs, 1, "stop", 10)
	step := ParseIntParam(params, rawArgs, 2, "step", 1)
	if step <= 0 {
		step = 1
	}

	var res []int
	for i := start; i < stop; i += step {
		res = append(res, i)
	}
	return res
}

// GenerateRandomSequence extracts a random slice from a list
func GenerateRandomSequence(ctx *Context, params map[string]interface{}, rawArgs []string) []interface{} {
	list := extractDataList(ctx, params, rawArgs, 0)
	if len(list) == 0 {
		return []interface{}{}
	}
	size := ParseIntParam(params, rawArgs, 0, "size", len(list)/2)
	if size < 1 {
		size = 1
	}
	if size > len(list) {
		size = len(list)
	}
	start := ctx.RNG.Intn(len(list) - size + 1)
	return list[start : start+size]
}

// GenerateShuffle shuffles a list
func GenerateShuffle(ctx *Context, params map[string]interface{}, rawArgs []string) []interface{} {
	list := extractDataList(ctx, params, rawArgs, 0)
	if len(list) == 0 {
		return []interface{}{}
	}
	shuffled := make([]interface{}, len(list))
	copy(shuffled, list)
	ctx.RNG.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})
	return shuffled
}
