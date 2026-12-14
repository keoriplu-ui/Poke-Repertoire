package structures

type Trainers struct {
	Id              int     `json:"id"`
	Name            string  `json:"name"`
	Age             int     `json:"age"`
	Origin_region 	string  `json:"origin_region"`
	Origin_city  	string  `json:"origin_city"`
	Best_buddy_link	string	`json:"best_buddy"`
	Best_buddy   	Pokemon 
	Team           	string  `json:"team"`
	IndexComparison  int
}
