# dataGenerate

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go)](https://go.dev/)
[![WebAssembly](https://img.shields.io/badge/WebAssembly-WASM-654FF0?logo=webassembly)](https://webassembly.org/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**dataGenerate** is a fast, flexible, and dependency-free mock data generator written in **Go**. It can run natively as a high-performance **CLI tool**, serve a modern **browser interface**, or compile to **WebAssembly (WASM)** for zero-backend client-side mock data generation in any frontend application.

Inspired by [FakeBase](https://github.com/Matheus-Cezario/FakeBase), **dataGenerate** brings an extensive catalog of realistic generators, cross-field dependency resolution, pipe transformations, nested data structures, and deterministic seeding to both the web browser and the terminal.

---

## Features

- ⚡ **Zero External Runtime Dependencies**: Built purely with the standard Go library.
- 🌐 **WebAssembly & Browser Ready**: Runs 100% client-side in the browser via `main.wasm`.
- 💻 **Standalone Native CLI**: Generate thousands of records directly from your terminal or shell scripts.
- 🧩 **Rich Generator Catalog**: Over 40 built-in generators covering people, Brazilian documents (CPF/CNPJ/RG), locations, commerce, dates, networks, masks, and identifiers.
- 🔀 **Field Dependencies**: Link fields using `__fieldName` (e.g. generate emails matching a generated name or gender).
- 🛠️ **Transforms (Pipes)**: Chain formatting pipes like `| upper | currency | pad | truncate`.
- 📦 **Nested Structures**: Full support for nested JSON objects and arrays of arbitrary sub-specifications.
- 🎲 **Deterministic Seeds**: Replay identical datasets with custom random seeds.
- 🔄 **Backwards Compatible**: Works with legacy schemas (`"name:m"`, `"number:10:25"`, `"choise:..."`, `"choiseAny:..."`).

---

## Quick Start

### 1. WebAssembly Browser Interface

Start the local static server to use the interactive Web UI:

```bash
go run server/main.go
```

Open your browser at **http://localhost:9090**.

The web interface includes:
- **Interactive JSON Editor** with syntax highlighting and tree/code view.
- **Preset Templates** (Brazilian Customers, E-Commerce, Employees, Nested Orders).
- **Built-in Cheatsheet** with searchable documentation and one-click copy.
- **Instant JSON & CSV Export**.

#### Recompiling WebAssembly

If you modify Go files in `generate/` or `main_wasm.go`, rebuild `main.wasm`:

```powershell
# PowerShell (Windows)
$env:GOOS="js"; $env:GOARCH="wasm"; go build -o server/assets/main.wasm .
```

```bash
# Bash (Linux / macOS)
GOOS=js GOARCH=wasm go build -o server/assets/main.wasm .
```

---

### 2. Standalone CLI Tool

Build the native executable:

```bash
go build -o datagenerate.exe .
```

#### CLI Examples

```bash
# Generate 5 records using the default schema
./datagenerate -n 5

# Generate using a JSON schema file
./datagenerate -schema schema.json -n 50 -output mock_users.json

# Pass inline schema directly
./datagenerate -inline '{"id":"uuid","name":"humanName:m","price":"price:10:100 | currency"}' -n 3

# Deterministic output with random seed
./datagenerate -n 10 -seed 42

# View generator and transform catalog
./datagenerate -catalog
```

---

## Schema Syntax

### 1. Concise String Shorthand

Define fields with `"generatorName:arg1:arg2..."` and optional transform pipes `| transform`:

```json
{
  "id": "autoIncrement:1000:1",
  "name": "humanName:m",
  "email": "email:__name:mycompany.com",
  "cpf": "cpf:true",
  "city": "city",
  "salary": "number:3000:12000:float:2 | currency:R$ :true:2",
  "tags": "chooseSeveral:2:true:Golang:WASM:React:Docker"
}
```

### 2. Object / Map Specification

For advanced options, use the object syntax:

```json
{
  "code": {
    "method": "pattern",
    "mask": "PRD-####-!!"
  },
  "price": {
    "method": "number",
    "start": 10.5,
    "stop": 99.9,
    "precision": 2,
    "transform": ["round", "currency"]
  },
  "status": {
    "method": "choice",
    "data": ["Pending", "Paid", "Shipped"],
    "weights": [2, 5, 3]
  },
  "address": {
    "method": "object",
    "fields": {
      "street": "street",
      "city": "city",
      "state": "state:true",
      "cep": "cep"
    }
  }
}
```

---

## Field Dependencies & Template Strings

Fields can reference previously generated values in the same row using the `__` prefix or `{fieldName}` interpolation:

```json
{
  "gender": "choice:m:f",
  "fullName": "humanName:__gender",
  "email": "email:__fullName:empresa.com.br",
  "bio": "template:Olá, meu nome é {fullName} e sou de {city}."
}
```

---

## Generator Catalog

### People & Identity

| Generator | Description | Parameters / Example | Aliases |
| :--- | :--- | :--- | :--- |
| `humanName` | Full person name | `gender: m \| f \| all`, `valueFormat: full \| first \| last`<br>`"name:m"` | `name`, `nome` |
| `firstName` | First name only | `gender: m \| f \| all`<br>`"firstName:f"` | `primeironome` |
| `lastName` | Surname / Family name | `"lastName"` | `sobrenome` |
| `email` | Email address (can derive from field) | `name`, `domain`<br>`"email:__name:empresa.com.br"` | — |
| `username` | Account username | `"username"` | `userName`, `usuario` |
| `password` | Random secure password | `length`, `special`<br>`"password:16:true"` | `senha` |
| `phone` | Phone number | `format: br \| us \| international`<br>`"phone:br"` | `phoneNumber`, `telefone` |
| `cpf` | Valid Brazilian CPF with check digits | `formatted: true \| false`<br>`"cpf:true"` | — |
| `cnpj` | Valid Brazilian CNPJ with check digits | `formatted: true \| false`<br>`"cnpj:true"` | — |
| `rg` | Brazilian RG identity document | `formatted: true \| false`<br>`"rg:true"` | — |

### Location

| Generator | Description | Parameters / Example | Aliases |
| :--- | :--- | :--- | :--- |
| `address` | Full address line | `"address"` | `endereco` |
| `street` | Street name and number | `"street"` | `rua` |
| `city` | Brazilian & world cities | `"city"` | `cidade` |
| `state` | State name or abbreviation | `abbr: true \| false`<br>`"state:true"` | `estado` |
| `country` | Country name | `"country"` | `pais` |
| `postcode` | Postal code / Brazilian CEP | `formatted: true \| false`<br>`"cep:true"` | `zipCode`, `cep` |
| `coordinates` | Latitude & longitude coordinates | `asObject: true \| false`<br>`"coordinates:true"` | `coordenadas` |

### Business & Commerce

| Generator | Description | Parameters / Example | Aliases |
| :--- | :--- | :--- | :--- |
| `company` | Business / company name | `"company"` | `empresa` |
| `jobTitle` | Profession / job role | `"jobTitle"` | `job`, `cargo` |
| `creditCard` | Fictitious credit card number | `brandOnly: true \| false`<br>`"creditCard"` | `cartao` |
| `currencyCode` | 3-letter currency code (BRL, USD, EUR) | `"currencyCode"` | `moeda` |
| `product` | Commercial product name | `"product"` | `productName`, `produto` |
| `category` | Department / category | `"category"` | `department`, `categoria` |
| `price` | Random price in range | `min`, `max`, `precision`<br>`"price:10:250:2"` | `preco` |

### Primitives & Identifiers

| Generator | Description | Parameters / Example | Aliases |
| :--- | :--- | :--- | :--- |
| `number` | Random number within range | `start`, `stop`, `type: int \| float`, `precision`, `step`<br>`"number:10:100"` | `numero` |
| `integer` | Random integer | `start`, `stop`, `step`<br>`"integer:18:65:1"` | `int`, `inteiro` |
| `float` | Random float | `start`, `stop`, `precision`<br>`"float:0:1:4"` | `decimal` |
| `boolean` | Random boolean | `chance: 0.0 to 1.0`<br>`"boolean:0.8"` | `bool`, `booleano` |
| `constant` | Fixed constant value | `"constant:active"` | `const`, `constante` |
| `uuid` | UUID Version 4 | `upper: bool`, `dashes: bool`<br>`"uuid"` | `uuidv4` |
| `objectId` | 24-char hex MongoDB ObjectId | `"objectId"` | — |
| `randID` | Random ID string | `type: hex \| dec \| alnum`, `size`, `prefix`<br>`"randID:alnum:12:USR-"` | `randId` |
| `autoIncrement` | Incrementing counter per field | `start`, `step`<br>`"autoIncrement:1000:1"` | `counter`, `contador` |
| `nanoid` | URL-safe compact unique ID | `size`<br>`"nanoid:10"` | — |

### Dates & Temporal

| Generator | Description | Parameters / Example | Aliases |
| :--- | :--- | :--- | :--- |
| `date` | Formatted date | `format`, `type: past \| future \| all`, `range`<br>`"date:02/01/2006:past:5"` | `data` |
| `isoDate` | ISO 8601 / RFC3339 date-time | `type: past \| future \| all`, `range`, `dateOnly`<br>`"isoDate:past:2:true"` | — |
| `timestamp` | Unix epoch timestamp | `unit: s \| ms`, `type: past \| future \| all`<br>`"timestamp:s:past:1"` | `unix` |
| `time` | Time of day (HH:MM:SS) | `format`<br>`"time"` | `hora` |
| `age` | Age integer | `min`, `max`<br>`"age:18:70"` | `idade` |

### Text, Web & Media

| Generator | Description | Parameters / Example | Aliases |
| :--- | :--- | :--- | :--- |
| `word` | Random word(s) | `count`<br>`"word:3"` | `words`, `palavra` |
| `sentence` | Sentence | `words`<br>`"sentence:8"` | `frase` |
| `paragraph` | Text paragraph | `sentences`<br>`"paragraph:2"` | `paragrafo` |
| `text` | Character-constrained text block | `maxChars`<br>`"text:200"` | `lorem`, `texto` |
| `slug` | URL slug | `value`, `separator`<br>`"slug:__product"` | — |
| `template` | String interpolation | `pattern`, `default`<br>`"template:Item #{code} - {product}"` | `format` |
| `pattern` | Character mask (`#` digit, `?` lower, `!` upper, `*` alnum) | `mask`<br>`"pattern:PRD-####-!!"` | `mask`, `mascara` |
| `color` | Color (hex, rgb, name) | `valueFormat: hex \| rgb \| name`<br>`"color:hex"` | `cor` |
| `imageUrl` | Placeholder image URL | `width`, `height`<br>`"imageUrl:400:300"` | `avatar`, `imagem` |
| `url` | Website URL | `"url"` | — |
| `domain` | Domain name | `"domain"` | `dominio` |
| `ipv4` / `ipv6` | IP network address | `"ipv4"` / `"ipv6"` | — |
| `macAddress` | Network MAC address | `"macAddress"` | `mac` |
| `userAgent` | Browser User-Agent string | `"userAgent"` | — |
| `fileName` | File name with extension | `extension`<br>`"fileName:pdf"` | `arquivo` |
| `mimeType` | MIME type header | `"mimeType"` | — |

### Lists & Sequences

| Generator | Description | Parameters / Example | Aliases |
| :--- | :--- | :--- | :--- |
| `choice` | Pick single item from options | `"choice:Admin:Editor:Viewer"` | `choise`, `escolha` |
| `chooseSeveral` | Pick multiple items from options | `"chooseSeveral:2:true:A:B:C:D"` | `choiceAny`, `choiseAny`, `sample` |
| `sequence` | Cycle sequentially through items across rows | `"sequence:Pending:Active:Archived"` | `sequencia` |
| `numericSequence` | Arithmetic progression array | `start`, `stop`, `step`<br>`"numericSequence:0:10:2"` | — |
| `randomSequence` | Random contiguous subslice | `"randomSequence:2:Red:Green:Blue:Yellow"` | — |
| `shuffle` | Shuffled array of items | `"shuffle:1:2:3:4:5"` | `embaralhar` |

### Nested Structures

| Generator | Description | Example | Aliases |
| :--- | :--- | :--- | :--- |
| `object` | Nested JSON object | `{"method": "object", "fields": {"city": "city", "street": "street"}}` | `nested`, `objeto` |
| `array` | Array of sub-generated items | `{"method": "array", "of": "word", "min": 2, "max": 5}` | `list`, `lista` |

---

## Transforms (Pipes)

Transforms can be chained using the pipe `|` operator in string format or specified as a list in object format:

```json
{
  "name": "humanName:m | upper",
  "price": "number:100:500:float:2 | currency:R$ :true:2",
  "doc": "constant:123456789 | hide:4:*",
  "padded": "autoIncrement:1 | pad:6:0:left"
}
```

### Available Transforms

- **Text**: `upper`, `lower`, `title`, `capitalize`, `trim`, `prefix`, `suffix`, `replace`, `truncate`, `pad`, `hide`, `slug`
- **Numbers**: `round`, `floor`, `ceil`, `abs`, `multiply`, `currency`, `toInt`, `toFloat`, `toString`, `toBool`
- **Lists & Dates**: `dateFormat`, `join`, `split`, `unique`, `sort`, `length`, `jsonString`

---

## JavaScript / WebAssembly Integration

To use `dataGenerate` directly in your own JavaScript / TypeScript project:

```html
<!DOCTYPE html>
<html>
<head>
    <script src="wasm_exec.js"></script>
</head>
<body>
    <script>
        const go = new Go();
        WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject).then((result) => {
            go.run(result.instance);
            
            // Define your schema
            const schema = {
                "name": "humanName:m",
                "cpf": "cpf:true",
                "email": "email:__name",
                "salary": "number:3000:9000 | currency:R$ :true:2"
            };

            // Call the Go WASM function
            const resultJSON = GOGenerate(JSON.stringify(schema), 5);
            const mockData = JSON.parse(resultJSON);
            console.log(mockData);
        });
    </script>
</body>
</html>
```

---

## Running Tests

Run the full Go test suite:

```bash
go test -v ./generate
```

---

## License

This project is licensed under the MIT License.
