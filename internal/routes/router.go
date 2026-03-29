package routes

import (
	"inventario/internal/handlers"

	"github.com/gorilla/mux"
)

func SetupRouter() *mux.Router {
	r := mux.NewRouter()

	//direcciones de api con sus metodos
	r.HandleFunc("/productos", handlers.ObtenerProductos).Methods("GET")
	r.HandleFunc("/productos/{id}", handlers.ObtenerProducto).Methods("GET")
	r.HandleFunc("/productos", handlers.CrearProducto).Methods("POST")
	r.HandleFunc("/productos/{id}", handlers.ActualizarProducto).Methods("PUT")
	r.HandleFunc("/productos/{id}", handlers.EliminarProducto).Methods("DELETE")

	r.HandleFunc("/clientes", handlers.ObtenerClientes).Methods("GET")
	r.HandleFunc("/clientes/{id}", handlers.ObtenerCliente).Methods("GET")
	r.HandleFunc("/clientes", handlers.CrearCliente).Methods("POST")
	r.HandleFunc("/clientes/{id}", handlers.ActualizarCliente).Methods("PUT")
	r.HandleFunc("/clientes/{id}", handlers.EliminarCliente).Methods("DELETE")

	return r
}
