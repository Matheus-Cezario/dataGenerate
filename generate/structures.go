package generate

// GenerateObject creates a nested JSON object from a map of field specs
func GenerateObject(ctx *Context, params map[string]interface{}, rawArgs []string) (map[string]interface{}, error) {
	fieldsRaw, ok := params["fields"]
	if !ok || fieldsRaw == nil {
		return map[string]interface{}{}, nil
	}

	fieldsMap, ok := fieldsRaw.(map[string]interface{})
	if !ok {
		return map[string]interface{}{}, nil
	}

	res := make(map[string]interface{})
	for fieldName, fieldSpecRaw := range fieldsMap {
		spec, err := ParseFieldSpec(fieldName, fieldSpecRaw)
		if err != nil {
			return nil, err
		}
		val, err := GenerateFieldValue(ctx, spec)
		if err != nil {
			return nil, err
		}
		res[fieldName] = val
	}
	return res, nil
}

// GenerateArray creates an array of items generated according to an 'of' specification
func GenerateArray(ctx *Context, params map[string]interface{}, rawArgs []string) ([]interface{}, error) {
	ofRaw, ok := params["of"]
	if !ok || ofRaw == nil {
		return []interface{}{}, nil
	}

	spec, err := ParseFieldSpec(ctx.FieldName+"_item", ofRaw)
	if err != nil {
		return nil, err
	}

	var count int
	if _, ok := params["size"]; ok {
		count = ParseIntParam(params, rawArgs, 0, "size", 1)
	} else {
		minVal := ParseIntParam(params, rawArgs, 0, "min", 1)
		maxVal := ParseIntParam(params, rawArgs, 1, "max", 3)
		if minVal > maxVal {
			minVal, maxVal = maxVal, minVal
		}
		count = minVal + ctx.RNG.Intn(maxVal-minVal+1)
	}

	res := make([]interface{}, count)
	for i := 0; i < count; i++ {
		val, err := GenerateFieldValue(ctx, spec)
		if err != nil {
			return nil, err
		}
		res[i] = val
	}
	return res, nil
}
