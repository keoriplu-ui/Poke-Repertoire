package structures

type Teams struct {
	Id                  int    `json:"id"`
	Team_link			[]string `json:"pokemons"`
	Team_Pokemon		[]Pokemon 
}