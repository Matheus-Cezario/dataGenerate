//go:build !js || !wasm

package main

import (
	"dataGenerate/generate"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	schemaPath := flag.String("schema", "", "Path to JSON schema file")
	inlineSchema := flag.String("inline", "", "Inline JSON schema string")
	useStdin := flag.Bool("stdin", false, "Read schema from standard input")
	count := flag.Int("n", 1, "Number of items to generate")
	seed := flag.Int64("seed", 0, "Random seed (0 for non-deterministic)")
	showCatalog := flag.Bool("catalog", false, "Display available generators and transforms")
	outputFile := flag.String("output", "", "Output file path (default: stdout)")
	compact := flag.Bool("compact", false, "Output compact JSON without indentation")

	flag.Parse()

	if *showCatalog {
		catalog := generate.GetCatalog()
		b, _ := json.MarshalIndent(catalog, "", "  ")
		fmt.Println(string(b))
		return
	}

	var schemaBytes []byte
	var err error

	if *inlineSchema != "" {
		schemaBytes = []byte(*inlineSchema)
	} else if *schemaPath != "" {
		schemaBytes, err = os.ReadFile(*schemaPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading schema file: %v\n", err)
			os.Exit(1)
		}
	} else if *useStdin {
		schemaBytes, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading from stdin: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Default example schema
		defaultSchema := `{
  "name": "humanName:m",
  "id": "autoIncrement:1000",
  "email": "email:__name",
  "city": "city",
  "active": "boolean:0.8",
  "tags": "chooseSeveral:2:true:Golang:WebAssembly:JSON:Backend:Frontend"
}`
		schemaBytes = []byte(defaultSchema)
	}

	var schema interface{}
	if err := json.Unmarshal(schemaBytes, &schema); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing JSON schema: %v\n", err)
		os.Exit(1)
	}

	var opts []generate.Option
	if *seed != 0 {
		opts = append(opts, generate.WithSeed(*seed))
	}

	data, err := generate.Generate(schema, *count, opts...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating data: %v\n", err)
		os.Exit(1)
	}

	var outputBytes []byte
	if *compact {
		outputBytes, err = json.Marshal(data)
	} else {
		outputBytes, err = json.MarshalIndent(data, "", "  ")
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error serializing output: %v\n", err)
		os.Exit(1)
	}

	if *outputFile != "" {
		err = os.WriteFile(*outputFile, outputBytes, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Generated %d records into %s\n", *count, *outputFile)
	} else {
		fmt.Println(string(outputBytes))
	}
}
