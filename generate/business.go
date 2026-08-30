package generate

import (
	"fmt"
	"math"
)

// GenerateCompany generates a company name
func GenerateCompany(ctx *Context) string {
	prefix := CompanyPrefixes[ctx.RNG.Intn(len(CompanyPrefixes))]
	root := CompanyRoots[ctx.RNG.Intn(len(CompanyRoots))]
	suffix := CompanySuffixes[ctx.RNG.Intn(len(CompanySuffixes))]

	if ctx.RNG.Float32() > 0.4 {
		return fmt.Sprintf("%s %s %s", prefix, root, suffix)
	}
	return fmt.Sprintf("%s %s", prefix, suffix)
}

// GenerateJobTitle generates a job title / profession
func GenerateJobTitle(ctx *Context) string {
	return JobTitles[ctx.RNG.Intn(len(JobTitles))]
}

// GenerateCreditCard generates a dummy credit card number
func GenerateCreditCard(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	brandOnly := ParseBoolParam(params, rawArgs, 0, "brandOnly", false)
	brands := []string{"Visa", "Mastercard", "American Express", "Elo", "Hipercard"}
	if brandOnly {
		return brands[ctx.RNG.Intn(len(brands))]
	}

	p1 := ctx.RNG.Intn(9000) + 1000
	p2 := ctx.RNG.Intn(9000) + 1000
	p3 := ctx.RNG.Intn(9000) + 1000
	p4 := ctx.RNG.Intn(9000) + 1000
	return fmt.Sprintf("%04d %04d %04d %04d", p1, p2, p3, p4)
}

// GenerateCurrencyCode generates a 3-letter currency code (BRL, USD, EUR, etc.)
func GenerateCurrencyCode(ctx *Context) string {
	return CurrencyCodes[ctx.RNG.Intn(len(CurrencyCodes))]
}

// GenerateProduct generates a product name
func GenerateProduct(ctx *Context) string {
	return Products[ctx.RNG.Intn(len(Products))]
}

// GenerateCategory generates a product category / department
func GenerateCategory(ctx *Context) string {
	return Categories[ctx.RNG.Intn(len(Categories))]
}

// GeneratePrice generates a random price
func GeneratePrice(ctx *Context, params map[string]interface{}, rawArgs []string) float64 {
	min := ParseFloatParam(params, rawArgs, 0, "min", 10.0)
	max := ParseFloatParam(params, rawArgs, 1, "max", 500.0)
	precision := ParseIntParam(params, rawArgs, 2, "precision", 2)

	if min > max {
		min, max = max, min
	}

	val := min + ctx.RNG.Float64()*(max-min)
	pow := math.Pow(10, float64(precision))
	return math.Round(val*pow) / pow
}
