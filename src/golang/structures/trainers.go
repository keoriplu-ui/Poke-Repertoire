package structures

type Dresseur struct {
	Id               int    `json:"id"`
	Nom              string `json:"name"`
	Age              int    `json:"age"`
	Region_d_origine string `json:"origin_region"`
	Ville_d_origine  string `json:"origin_city"`
	Pokemon_favori   string `json:"best_buddy"`
	Equipe           string `json:"team"`
	ValueString      int
	IndexComparison  int
}
