package generate

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGenerateLegacyCompatibility(t *testing.T) {
	legacySchema := map[string]string{
		"nome":     "name:m",
		"id":       "number:10:25",
		"cidade":   "choise:Ouro Branco:Ouro Preto:Belo Horizonte",
		"produtos": "choiseAny:r:Bala:Sorvete:Ovo:Arroz:Batata:Chocolate",
	}

	result, err := Generate(legacySchema, 5, WithSeed(42))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if len(result) != 5 {
		t.Fatalf("Expected 5 items, got %d", len(result))
	}

	for i, row := range result {
		// check name is string
		nome, ok := row["nome"].(string)
		if !ok || len(nome) == 0 {
			t.Errorf("Row %d: invalid nome %v", i, row["nome"])
		}

		// check id is int between 10 and 25
		id, ok := row["id"].(int)
		if !ok || id < 10 || id > 25 {
			t.Errorf("Row %d: invalid id %v", i, row["id"])
		}

		// check cidade is string from options
		cidade, ok := row["cidade"].(string)
		if !ok || (cidade != "Ouro Branco" && cidade != "Ouro Preto" && cidade != "Belo Horizonte") {
			t.Errorf("Row %d: invalid cidade %v", i, row["cidade"])
		}

		// check produtos is slice of items
		produtos, ok := row["produtos"].([]interface{})
		if !ok || len(produtos) == 0 {
			t.Errorf("Row %d: invalid produtos %v", i, row["produtos"])
		}
	}
}

func TestGenerateAdvancedGenerators(t *testing.T) {
	schema := map[string]interface{}{
		"cpf":          "cpf",
		"cnpj":         "cnpj",
		"email":        "email:__nome",
		"nome":         "name:f",
		"uuid":         "uuid",
		"objectId":     "objectId",
		"company":      "company",
		"jobTitle":     "jobTitle",
		"address":      "address",
		"city":         "city",
		"state":        "state:true",
		"price":        "price:50:150:2 | currency",
		"code":         "pattern:PRD-####-!!",
		"active":       "boolean:0.9",
		"createdAt":    "isoDate:past:2",
		"counter":      "autoIncrement:100:10",
		"customMasked": map[string]interface{}{"method": "constant", "value": "123456789", "transform": []interface{}{map[string]interface{}{"method": "hide", "keep": 4}}},
	}

	result, err := Generate(schema, 3, WithSeed(123))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if len(result) != 3 {
		t.Fatalf("Expected 3 items, got %d", len(result))
	}

	for i, row := range result {
		// CPF format: 000.000.000-00
		cpf := row["cpf"].(string)
		if len(cpf) != 14 {
			t.Errorf("Row %d: invalid CPF length %s", i, cpf)
		}

		// CNPJ format: 00.000.000/0001-00
		cnpj := row["cnpj"].(string)
		if len(cnpj) != 18 {
			t.Errorf("Row %d: invalid CNPJ length %s", i, cnpj)
		}

		// Email derived from name
		email := row["email"].(string)
		if !strings.Contains(email, "@") {
			t.Errorf("Row %d: invalid email %s", i, email)
		}

		// UUID format: 8-4-4-4-12
		uuid := row["uuid"].(string)
		if len(uuid) != 36 {
			t.Errorf("Row %d: invalid uuid length %s", i, uuid)
		}

		// ObjectId: 24 hex
		objId := row["objectId"].(string)
		if len(objId) != 24 {
			t.Errorf("Row %d: invalid objectId length %s", i, objId)
		}

		// Price formatted as currency (contains R$)
		price := row["price"].(string)
		if !strings.Contains(price, "R$") {
			t.Errorf("Row %d: invalid currency %s", i, price)
		}

		// Pattern starts with PRD-
		code := row["code"].(string)
		if !strings.HasPrefix(code, "PRD-") {
			t.Errorf("Row %d: invalid pattern %s", i, code)
		}

		// Counter increases
		counter := row["counter"].(int)
		expectedCounter := 100 + i*10
		if counter != expectedCounter {
			t.Errorf("Row %d: expected counter %d, got %d", i, expectedCounter, counter)
		}

		// Custom masked
		masked := row["customMasked"].(string)
		if masked != "*****6789" {
			t.Errorf("Row %d: expected *****6789, got %s", i, masked)
		}
	}
}

func TestNestedStructures(t *testing.T) {
	schema := map[string]interface{}{
		"id": "uuid",
		"user": map[string]interface{}{
			"method": "object",
			"fields": map[string]interface{}{
				"name":  "name",
				"email": "email",
				"city":  "city",
			},
		},
		"tags": map[string]interface{}{
			"method": "array",
			"of":     "word",
			"min":    2,
			"max":    4,
		},
	}

	result, err := Generate(schema, 2, WithSeed(777))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("Expected 2 items, got %d", len(result))
	}

	for i, row := range result {
		userObj, ok := row["user"].(map[string]interface{})
		if !ok {
			t.Fatalf("Row %d: user is not a map", i)
		}
		if _, ok := userObj["name"].(string); !ok {
			t.Errorf("Row %d: user.name is missing or invalid", i)
		}

		tags, ok := row["tags"].([]interface{})
		if !ok || len(tags) < 2 || len(tags) > 4 {
			t.Errorf("Row %d: invalid tags slice %v", i, row["tags"])
		}
	}
}

func TestGetCatalog(t *testing.T) {
	catalog := GetCatalog()
	if catalog["generators"] == nil {
		t.Fatal("Expected generators in catalog")
	}
	if catalog["transforms"] == nil {
		t.Fatal("Expected transforms in catalog")
	}
}

func TestDeterministicSeed(t *testing.T) {
	schema := map[string]interface{}{
		"nome":   "name",
		"numero": "number:1:1000",
		"cor":    "color:hex",
	}

	res1, err1 := Generate(schema, 5, WithSeed(99999))
	res2, err2 := Generate(schema, 5, WithSeed(99999))
	if err1 != nil || err2 != nil {
		t.Fatalf("Errors: %v, %v", err1, err2)
	}

	b1, _ := json.Marshal(res1)
	b2, _ := json.Marshal(res2)

	if string(b1) != string(b2) {
		t.Fatalf("Seeded generations do not match:\n1: %s\n2: %s", string(b1), string(b2))
	}
}

func TestTransformsChaining(t *testing.T) {
	schema := map[string]interface{}{
		"text":   "constant:hello world | upper | prefix:MSG-",
		"price":  "number:100:100 | currency:USD :false:2",
		"padded": "constant:42 | pad:6:0:left",
		"slug":   "constant:Água de Coco | slug",
		"round":  "constant:123.45678 | round:2",
	}

	res, err := Generate(schema, 1, WithSeed(1))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	row := res[0]
	if row["text"] != "MSG-HELLO WORLD" {
		t.Errorf("Expected MSG-HELLO WORLD, got %v", row["text"])
	}
	if row["padded"] != "000042" {
		t.Errorf("Expected 000042, got %v", row["padded"])
	}
	if row["slug"] != "agua-de-coco" {
		t.Errorf("Expected agua-de-coco, got %v", row["slug"])
	}
	if row["round"] != 123.46 {
		t.Errorf("Expected 123.46, got %v", row["round"])
	}
}

func TestFieldReferences(t *testing.T) {
	schema := map[string]interface{}{
		"email":  "email:__name:mycompany.com",
		"name":   "name:__gender",
		"gender": "choice:m",
	}

	res, err := Generate(schema, 5, WithSeed(42))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	for i, row := range res {
		email := row["email"].(string)
		if !strings.HasSuffix(email, "@mycompany.com") {
			t.Errorf("Row %d: expected suffix @mycompany.com, got %s", i, email)
		}
	}
}

