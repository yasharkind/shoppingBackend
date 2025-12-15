package entity

type Order struct {
	Id		    int 	 `json:"id"`
	UserId		int      `json:"user_id"`
	ProductId   int      `json:"product_id"`
	FirstName   string   `json:"first_name"`
	LastName    string   `json:"last_name"`
	Address     string   `json:"address"`
	Apartment   string   `json:"apartment"`
	City	    string   `json:"city"`
	PostalCode  string   `json:"postal_code"`
	PhoneNumber string   `json:"phone_number"`
}
