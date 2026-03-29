package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"inventario/internal/database"
	"inventario/internal/models"

	"github.com/gorilla/mux"
)

// GET /productos
func ObtenerProductos(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query("SELECT * FROM productos")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var productos []models.Producto

	for rows.Next() {
		var p models.Producto
		err := rows.Scan(&p.ID, &p.Nombre, &p.Precio, &p.Cantidad, &p.FechaIngreso)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		productos = append(productos, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(productos)
}

// GET /productos/{id}
func ObtenerProducto(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	var p models.Producto

	err := database.DB.QueryRow(
		"SELECT * FROM productos WHERE id = ?", id,
	).Scan(&p.ID, &p.Nombre, &p.Precio, &p.Cantidad, &p.FechaIngreso)

	if err != nil {
		http.Error(w, "Producto no encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// POST /productos
func CrearProducto(w http.ResponseWriter, r *http.Request) {
	var p models.Producto
	json.NewDecoder(r.Body).Decode(&p)

	_, err := database.DB.Exec(
		"INSERT INTO productos (nombre, precio, cantidad, fecha_ingreso) VALUES (?, ?, ?, ?)",
		p.Nombre, p.Precio, p.Cantidad, p.FechaIngreso,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"mensaje":"Producto creado correctamente"}`))
}

// PUT /productos/{id}
func ActualizarProducto(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	var p models.Producto
	json.NewDecoder(r.Body).Decode(&p)

	_, err := database.DB.Exec(
		"UPDATE productos SET nombre=?, precio=?, cantidad=?, fecha_ingreso=? WHERE id=?",
		p.Nombre, p.Precio, p.Cantidad, p.FechaIngreso, id,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(`{"mensaje":"Producto actualizado"}`))
}

// DELETE /productos/{id}
func EliminarProducto(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	_, err := database.DB.Exec("DELETE FROM productos WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(`{"mensaje":"Producto eliminado"}`))
}
