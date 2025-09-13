package main

import (
	"database/sql"

	"github.com/google/uuid"
)

type Product struct {
	ID    string
	Name  string
	Price float64
}

func NewProduct(name string, price float64) *Product {
	return &Product{
		ID:    uuid.New().String(),
		Name:  name,
		Price: price,
	}
}

func main() {
	//conexao com banco de dados
	db, err := sql.Open("mysql", "root:admin@tcp(localhost:3306)/full_cycle")
	if err != nil {
		panic(err)
	}
	defer db.Close()
}
