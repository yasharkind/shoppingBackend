package entity
type User struct {
	Id			int    `json:"id"`
	Name		string `json:"name"`
	Lastname	string `json:"lastname"`
	Password    string `json:"password"`
	Email		string `json:"email"`
}
