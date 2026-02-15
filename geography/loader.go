package geography

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func LoadFromCSV(path string) (*World, error) {

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open csv: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read csv: %w", err)
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("csv contains no data")
	}

	world := &World{
		Countries: make(map[string]*Country),
		Provinces: make(map[string]*Province),
		Cities:    make(map[string]*City),
	}

	// Skip header
	for i := 1; i < len(rows); i++ {

		row := rows[i]
		if len(row) < 6 {
			continue
		}

		// Trim spaces
		cityName := strings.TrimSpace(row[3])
		provinceName := strings.TrimSpace(row[4])
		countryName := strings.TrimSpace(row[5])

		// Create Country (if not exists)
		if _, ok := world.Countries[countryName]; !ok {
			world.Countries[countryName] = &Country{
				Name: countryName,
			}
		}

		// Create Province (if not exists)
		if _, ok := world.Provinces[provinceName]; !ok {
			world.Provinces[provinceName] = &Province{
				Name:        provinceName,
				CountryName: countryName,
			}
		}

		// Always create city (we are assuming city names are unique else i would used some composition with county name)
		world.Cities[cityName] = &City{
			Name:         cityName,
			ProvinceName: provinceName,
			CountryName:  countryName,
		}
	}

	return world, nil
}
