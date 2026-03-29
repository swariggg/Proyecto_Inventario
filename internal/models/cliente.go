package models

type Cliente struct {
	ID        int    `json:"id"`
	Nombre    string `json:"nombre"`
	Apellido  string `json:"apellido"`
	Email     string `json:"email"`
	Direccion string `json:"direccion"`
	Telefono  string `json:"telefono"`
}
