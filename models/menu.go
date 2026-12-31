package models

type Menu struct {
	ID			int		`json:"id"`
	Nama		string	`json:"nama"`
	Harga		int		`json:"harga"`
	Kategori	string	`json:"kategori"`
}

type APIResponse struct {
	Status 		string	`json:"status"`
	Message 	string	`json:"message"`
	Data 		any 	`json:"data,omitempty"`
}