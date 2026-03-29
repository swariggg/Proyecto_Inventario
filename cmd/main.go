package main

import (
	"fmt"
	"log"
	"net/http"

	"inventario/internal/database"
	"inventario/internal/routes"
)

func main() {
	database.Conectar()
	r := routes.SetupRouter()

	fmt.Println("Servidor corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
