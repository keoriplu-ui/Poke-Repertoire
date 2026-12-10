package structures

type Pokemon struct {
	Id 					int 	`json:"id"`
	Name 				string 	`json:"name"`
	Picture 			string 	`json:"image"`
	Description 		string 	`json:"description"`
	First_type 			string 	`json:"first_type"`
	Second_type 		string 	`json:"second_type"`
	Generation 			int 	`json:"generation"`
	Signature_attack 	string 	`json:"signature_attack"`
}