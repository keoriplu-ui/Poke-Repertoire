package structures

type Trainers struct {
	Id               int     `json:"id"`
	Nom              string  `json:"name"`
	Age              int     `json:"age"`
	Region_d_origine string  `json:"origin_region"`
	Ville_d_origine  string  `json:"origin_city"`
	Pokemon_favori   Pokemon `json:"best_buddy"`
	Equipe           Teams  `json:"team"`
}
