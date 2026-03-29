package models

type Producto struct {
	ID           int     `json:"id"`
	Nombre       string  `json:"nombre"`
	Precio       float64 `json:"precio"`
	Cantidad     int     `json:"cantidad"`
	FechaIngreso string  `json:"fecha_ingreso"`
}
