package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

type App struct {
	Router *mux.Router
	Db     *sql.DB
}

func (app *App) Initialise(DB_USER string, DB_PASSWD string, DB_NAME string) error {
	connectionString := fmt.Sprintf("%v:%v@tcp(127.0.0.1)/%v", DB_USER, DB_PASSWD, DB_NAME)
	var err error
	app.Db, err = sql.Open("mysql", connectionString)

	if err != nil {
		log.Fatalln(err)
	}

	app.Router = mux.NewRouter().StrictSlash(true)

	app.HandleRoutes()

	return nil

}

func (app *App) Run(address string) {
	log.Fatal(http.ListenAndServe(address, app.Router))
}

func SendResponse(w http.ResponseWriter, StatusCode int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(StatusCode)
	w.Write(response)

}

func SendError(w http.ResponseWriter, StatusCode int, err string) {
	error_message := map[string]string{"error": err}
	SendResponse(w, StatusCode, error_message)
}

func (app *App) getAllProducts(w http.ResponseWriter, r *http.Request) {
	products, err := getAllProducts(app.Db)
	if err != nil {
		SendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	SendResponse(w, http.StatusOK, products)
}

func (app *App) getProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key, err := strconv.Atoi(vars["id"])

	if err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	p := product{Id: key}
	err = p.getProduct(app.Db)

	if err != nil {
		switch err {
		case sql.ErrNoRows:
			SendError(w, http.StatusNotFound, "No Product found")
		default:
			SendError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	SendResponse(w, http.StatusOK, p)

}

func (app *App) createProduct(w http.ResponseWriter, r *http.Request) {
	var p product

	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		SendError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	err = p.createProduct(app.Db)

	if err != nil {
		SendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	SendResponse(w, http.StatusCreated, p)
}

func (app *App) HandleRoutes() {
	app.Router.HandleFunc("/products", app.getAllProducts).Methods("GET")
	app.Router.HandleFunc("/products/{id}", app.getProduct).Methods("GET")
	app.Router.HandleFunc("/product", app.createProduct).Methods("POST")
}
