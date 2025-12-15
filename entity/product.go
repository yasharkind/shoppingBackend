package entity

type Product struct {
	Id          int    `json:"id"`
	Title  	    string `json:"title"`
	Image       string `json:"image"`
	Category    string `json:"category"`
	Price       int    `json:"price"`
	Description int    `json:"description"`
	Stock       int    `json:"stock"`
}
