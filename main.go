package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

type Product struct { //Define o tipo do produto
	ID    string
	Name  string
	Price float64
}

func NewProduct(name string, price float64) *Product { //Construtor do produto
	return &Product{
		ID:    uuid.New().String(),
		Name:  name,
		Price: price,
	}
}

func main() {
	//Conexao com banco de dados
	db, err := sql.Open("mysql", "root:admin@tcp(localhost:3306)/full_cycle")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	product := NewProduct("Notebook", 5000) //Cria um novo produto
	err = insertProduct(db, product)
	if err != nil {
		panic(err)
	}

	product.Price = 4500            //Atualiza o preco do produto
	err = upateProduct(db, product) //Atualiza o produto no banco de dados
	if err != nil {
		panic(err)
	}

	p, err := selectProduct(db, product.ID) //Seleciona o produto do banco de dados
	if err != nil {
		panic(err)
	}
	fmt.Printf("Product: %s, Price: %.2f\n", p.Name, p.Price)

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

func selectProduct(db *sql.DB, id string) (*Product, error) {
	stmt, err := db.Prepare("SELECT id, name, price FROM products WHERE id = ?")
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	var p Product
	err = stmt.QueryRow(id).Scan(&p.ID, &p.Name, &p.Price)
	if err != nil {
		return nil, err
	}
	return &p, nil
}
