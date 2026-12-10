package structures

type Teams struct {
	Id                  int    `json:"id"`
	Equipe_lien			[]string `json:"pokemons"`
	Equipe_pokemon		[]Pokemon 
}