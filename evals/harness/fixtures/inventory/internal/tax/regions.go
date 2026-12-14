// Package tax computes sales tax per region.
package tax

// Rate holds the tax rates of one region in basis points.
type Rate struct {
	Standard int64
	Reduced  int64
}

// Regions lists the regions the service sells to.
var Regions = map[string]Rate{
	"US-NY": {Standard: 887, Reduced: 400},
	"US-CA": {Standard: 725, Reduced: 325},
	"US-TX": {Standard: 625, Reduced: 0},
	"US-WA": {Standard: 650, Reduced: 0},
	"US-FL": {Standard: 600, Reduced: 250},
	"US-IL": {Standard: 625, Reduced: 100},
	"US-OR": {Standard: 0, Reduced: 0},
	"CA-ON": {Standard: 1300, Reduced: 500},
	"CA-BC": {Standard: 1200, Reduced: 500},
	"DE":    {Standard: 1900, Reduced: 700},
	"FR":    {Standard: 2000, Reduced: 550},
	"ES":    {Standard: 2100, Reduced: 1000},
	"NL":    {Standard: 2100, Reduced: 900},
	"IT":    {Standard: 2200, Reduced: 1000},
	"GB":    {Standard: 2000, Reduced: 500},
}
