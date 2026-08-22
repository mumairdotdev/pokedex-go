package pokeapi

type Pokemon struct {
	BaseExperience int           `json:"base_experience"`
	Name           string        `json:"name"`
	Height         int           `json:"height"`
	Weight         int           `json:"weight"`
	Stats          []PokemonStat `json:"stats"`
	Types          []PokemonType `json:"types"`
}

type PokemonStat struct {
	BaseStat int           `json:"base_stat"`
	Stat     NamedResource `json:"stat"`
}

type PokemonType struct {
	Type NamedResource `json:"type"`
}

type NamedResource struct {
	Name string `json:"name"`
}
