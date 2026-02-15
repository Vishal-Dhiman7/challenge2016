package distributor

import (
	"fmt"

	"qube-cinema/geography"
)

type Distributor struct {
	Name    string
	parent  *Distributor
	world   *geography.World
	include map[string]bool
	exclude map[string]bool
}

func NewDistributor(name string, parent *Distributor, world *geography.World) *Distributor {
	return &Distributor{
		Name:    name,
		parent:  parent,
		world:   world,
		include: make(map[string]bool),
		exclude: make(map[string]bool),
	}
}

// Add Include
func (d *Distributor) AddInclude(code string) error {

	// Child cannot exceed parent
	if d.parent != nil {
		if !d.parent.HasPermission(code) {
			return fmt.Errorf("%s cannot include %s (not allowed by parent)", d.Name, code)
		}
	}

	d.include[code] = true
	return nil
}

func (d *Distributor) AddExclude(code string) {
	d.exclude[code] = true
}

// Permission Check
func (d *Distributor) HasPermission(code string) bool {

	city, province, country, found := d.resolveRegion(code)
	if !found {
		// Ideally we can log or return error if it is invalid code.
		fmt.Println("Invalid region:", code)
		return false
	}

	// Check Exclusion
	if d.exclude[city] || d.exclude[province] || d.exclude[country] {
		return false
	}

	// Check Inclusion
	if d.include[city] || d.include[province] || d.include[country] {
		if d.parent != nil {
			return d.parent.HasPermission(code)
		}
		return true
	}

	// Check parents
	if d.parent != nil {
		return d.parent.HasPermission(code)
	}

	return false
}

// Region Resolution (O(1))
func (d *Distributor) resolveRegion(name string) (string, string, string, bool) {

	// Country
	if country, ok := d.world.Countries[name]; ok {
		return "", "", country.Name, true
	}

	// Province
	if province, ok := d.world.Provinces[name]; ok {
		return "", province.Name, province.CountryName, true
	}

	// City
	if city, ok := d.world.Cities[name]; ok {
		return city.Name, city.ProvinceName, city.CountryName, true
	}

	return "", "", "", false
}
