//go:build js && wasm

package main

import (
	"dataGenerate/generate"
	"encoding/json"
	"fmt"
	"syscall/js"
)

func jsonWrapper() js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) < 2 {
			fmt.Printf("GOGenerate: Invalid number of arguments passed (expected at least 2)\n")
			return `{"error": "Invalid arguments. Usage: GOGenerate(schemaJSON, quantity, [optionsJSON])"}`
		}

		inputJSON := args[0].String()
		qtd := args[1].Int()

		var opts []generate.Option

		// Optional 3rd argument for options (e.g. {"seed": 42})
		if len(args) >= 3 && !args[2].IsNull() && !args[2].IsUndefined() {
			optsJSON := args[2].String()
			if optsJSON != "" {
				var optMap map[string]interface{}
				if err := json.Unmarshal([]byte(optsJSON), &optMap); err == nil {
					if seedVal, ok := optMap["seed"]; ok {
						if seedNum, ok := seedVal.(float64); ok {
							opts = append(opts, generate.WithSeed(int64(seedNum)))
						}
					}
				}
			}
		}

		var inputFormat interface{}
		err := json.Unmarshal([]byte(inputJSON), &inputFormat)
		if err != nil {
			errStr := fmt.Sprintf(`{"error": "Unable to parse JSON schema: %s"}`, err.Error())
			fmt.Println(errStr)
			return errStr
		}

		data, err := generate.Generate(inputFormat, qtd, opts...)
		if err != nil {
			errStr := fmt.Sprintf(`{"error": "Failed to generate data: %s"}`, err.Error())
			fmt.Println(errStr)
			return errStr
		}

		dataJSON, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return fmt.Sprintf(`{"error": "Failed to serialize generated data: %s"}`, err.Error())
		}

		return string(dataJSON)
	})
}

func catalogWrapper() js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		catalog := generate.GetCatalog()
		b, err := json.MarshalIndent(catalog, "", "  ")
		if err != nil {
			return `{"error": "Failed to serialize catalog"}`
		}
		return string(b)
	})
}

func main() {
	js.Global().Set("GOGenerate", jsonWrapper())
	js.Global().Set("GOGetCatalog", catalogWrapper())
	fmt.Println("dataGenerate WebAssembly initialized successfully.")
	select {}
}
