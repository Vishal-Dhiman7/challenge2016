package geography

type City struct {
	Code         string
	Name         string
	ProvinceName string
	CountryName  string
}

type Province struct {
	Code        string
	Name        string
	CountryName string
}

type Country struct {
	Code string
	Name string
}

type World struct {
	Countries map[string]*Country
	Provinces map[string]*Province
	Cities    map[string]*City
}
