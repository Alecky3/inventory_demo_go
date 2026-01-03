package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
)

var a App

func TestMain(m *testing.M) {
	err := a.Initialise(DB_USER, DB_PASSWD, "test")

	if err != nil {
		log.Fatal("Error initializing the database")
	}
	createTable()
	m.Run()
}

func createTable() {
	query := `CREATE TABLE IF NOT EXISTS Product (
	id int primary key auto_increment,
	name varchar(255),
	quantity int,
	price decimal(13,2)
	)`

	_, err := a.Db.Exec(query)

	if err != nil {
		log.Fatal(err)
	}
}
func clearTable() {
	a.Db.Exec("DELETE FROM Product")
	//a.Db.Exec("ALTER TABLE Product AUTO_INCREMENT=1")
}

func addProduct(name string, quantity int, price float64) {
	query := fmt.Sprintf("INSERT INTO Product (name,quantity,price) VALUES('%v',%v,%v)", name, quantity, price)

	_, err := a.Db.Exec(query)

	if err != nil {
		log.Fatal(err)
	}
}
func TestGetProduct(t *testing.T) {
	clearTable()
	addProduct("pencil", 10, 500)
	request, _ := http.NewRequest("GET", "/products/1", nil)
	response := sendRequest(request)
	checkStatusCode(t, http.StatusOK, response.Code)
}

func checkStatusCode(t *testing.T, expectedStatusCode int, actualStatusCode int) {
	if expectedStatusCode != actualStatusCode {
		t.Errorf("Expected status: %v, Received: %v", expectedStatusCode, actualStatusCode)
	}
}

func sendRequest(req *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	a.Router.ServeHTTP(recorder, req)
	return recorder
}
