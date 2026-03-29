package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func Conectar() {
	var err error
	dsn := "root:El14nn4suas200628/@tcp(127.0.0.1:3306)/inventario"
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		panic(err)
	}

	if err = DB.Ping(); err != nil {
		panic(err)
	}

	fmt.Println("Conexión a MySQL exitosa.")
}
