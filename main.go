package main

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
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

	product := NewProduct("Notebook", 5000)
	err = insertProduct(db, product)
	if err != nil {
		panic(err)
	}

}

func insertProduct(db *sql.DB, product *Product) error {
	stm, err := db.Prepare("INSERT INTO products(id, name, price) VALUES(?, ?, ?)")
	if err != nil {
		return err
	}
	defer stm.Close()
	_, err = stm.Exec(product.ID, product.Name, product.Price)
	if err != nil {
		return err
	}

	return nil
}

func upateProduct(db *sql.DB, product *Product) error {
	stm, err := db.Prepare("UPDATE products SET name = ?, price = ? WHERE id = ?")
	if err != nil {
		return err
	}
	defer stm.Close()
	_, err = stm.Exec(product.Name, product.Price, product.ID)
	if err != nil {
		return err
	}

	return nil
}
