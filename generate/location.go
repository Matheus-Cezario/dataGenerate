package generate

import (
	"fmt"
	"math"
)

// GenerateAddress generates a full address line
func GenerateAddress(ctx *Context) string {
	stType := StreetTypes[ctx.RNG.Intn(len(StreetTypes))]
	stName := StreetNames[ctx.RNG.Intn(len(StreetNames))]
	number := ctx.RNG.Intn(2000) + 1
	city := Cities[ctx.RNG.Intn(len(Cities))]
	st := BrazilianStates[ctx.RNG.Intn(len(BrazilianStates))]

	return fmt.Sprintf("%s %s, %d - %s, %s", stType, stName, number, city, st.Abbr)
}

// GenerateStreet generates a street name and number
func GenerateStreet(ctx *Context) string {
	stType := StreetTypes[ctx.RNG.Intn(len(StreetTypes))]
	stName := StreetNames[ctx.RNG.Intn(len(StreetNames))]
	number := ctx.RNG.Intn(2000) + 1
	return fmt.Sprintf("%s %s, %d", stType, stName, number)
}

// GenerateCity generates a city name
func GenerateCity(ctx *Context) string {
	return Cities[ctx.RNG.Intn(len(Cities))]
}

// GenerateState generates a state name or abbreviation
func GenerateState(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	abbr := ParseBoolParam(params, rawArgs, 0, "abbr", false)
	state := BrazilianStates[ctx.RNG.Intn(len(BrazilianStates))]
	if abbr {
		return state.Abbr
	}
	return state.Name
}

// GenerateCountry generates a country name
func GenerateCountry(ctx *Context) string {
	return Countries[ctx.RNG.Intn(len(Countries))]
}

// GeneratePostcode generates a postal code / CEP
func GeneratePostcode(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	formatted := ParseBoolParam(params, rawArgs, 0, "formatted", true)
	p1 := ctx.RNG.Intn(90000) + 10000
	p2 := ctx.RNG.Intn(900) + 100
	if formatted {
		return fmt.Sprintf("%05d-%03d", p1, p2)
	}
	return fmt.Sprintf("%05d%03d", p1, p2)
}

// GenerateCoordinates generates geographic coordinates
func GenerateCoordinates(ctx *Context, params map[string]interface{}, rawArgs []string) interface{} {
	asObject := ParseBoolParam(params, rawArgs, 0, "asObject", true)

	// Generate realistic latitude (-90 to 90) and longitude (-180 to 180)
	lat := math.Round((ctx.RNG.Float64()*180.0-90.0)*1000000) / 1000000
	lng := math.Round((ctx.RNG.Float64()*360.0-180.0)*1000000) / 1000000

	if asObject {
		return map[string]interface{}{
			"lat": lat,
			"lng": lng,
		}
	}
	return []float64{lat, lng}
}
