package main

import (
	"database/sql"
	"fmt"
)

type product struct {
	Id       int     `json:"id"`
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

func getAllProducts(db *sql.DB) ([]product, error) {
	query := "SELECT id,name,quantity,price FROM Product"
	rows, err := db.Query(query)

	if err != nil {
		return nil, err
	}

	var products = []product{}

	for rows.Next() {
		var p product
		err := rows.Scan(&p.Id, &p.Name, &p.Quantity, &p.Price)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products[:], nil
}

func (p *product) getProduct(db *sql.DB) error {
	query := fmt.Sprintf("SELECT name,quantity, price from Product WHERE id=%v", p.Id)

	row := db.QueryRow(query)
	err := row.Scan(&p.Name, &p.Quantity, &p.Price)
	if err != nil {
		return err
	}
	return err
}

func (p * product) createProduct(db *sql.DB) error {
	query := fmt.Sprintf("INSERT INTO Product(name,quantity,price) VALUES('%v',%v,%v)",p.Name,p.Quantity,p.Price)
	result,err := db.Exec(query)

	if err != nil {
		return  err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return err
	}

	p.Id = int(id)

	return nil
}