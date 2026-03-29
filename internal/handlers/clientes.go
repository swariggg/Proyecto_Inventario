package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"inventario/internal/database"
	"inventario/internal/models"

	"github.com/gorilla/mux"
)

func ObtenerClientes(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query("SELECT * FROM clientes")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError) //eror de servidor web
		return
	}
	defer rows.Close()

	var clientes []models.Cliente

	for rows.Next() {
		var c models.Cliente
		err := rows.Scan(&c.ID, &c.Nombre, &c.Apellido, &c.Email, &c.Direccion, &c.Telefono)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		clientes = append(clientes, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clientes)
}

func ObtenerCliente(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	var c models.Cliente

	err := database.DB.QueryRow(
		"SELECT * FROM clientes WHERE id = ?", id,
	).Scan(&c.ID, &c.Nombre, &c.Apellido, &c.Email, &c.Direccion, &c.Telefono)

	if err != nil {
		http.Error(w, "Cliente no encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func CrearCliente(w http.ResponseWriter, r *http.Request) {
	var c models.Cliente
	json.NewDecoder(r.Body).Decode(&c)

	_, err := database.DB.Exec(
		"INSERT INTO clientes (nombre, apellido, email, direccion, telefono) VALUES (?, ?, ?, ?, ?)",
		c.Nombre, c.Apellido, c.Email, c.Direccion, c.Telefono,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"mensaje":"Cliente creado correctamente"}`))
}

func ActualizarCliente(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	var c models.Cliente
	json.NewDecoder(r.Body).Decode(&c)

	_, err := database.DB.Exec(
		"UPDATE clientes SET nombre=?, apellido=?, email=?, direccion=?, telefono=? WHERE id=?",
		c.Nombre, c.Apellido, c.Email, c.Direccion, c.Telefono, id,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(`{"mensaje":"Cliente actualizado"}`))
}

func EliminarCliente(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	_, err := database.DB.Exec("DELETE FROM clientes WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(`{"mensaje":"Cliente eliminado"}`))
}
