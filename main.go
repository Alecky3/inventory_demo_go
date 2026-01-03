package main

func main() {
	app := App{}

	app.Initialise(DB_USER, DB_PASSWD, DB_NAME)
	app.Run("localhost:5001")
}
