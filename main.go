package main

import (
	"aprende-golang/internal/service"
	"aprende-golang/internal/store"
	"aprende-golang/internal/transport"
	"database/sql"
	
	_"github.com/mattn/go-sqlite3"
	"fmt"
	"log"
	"net/http"
)

func main() {
	//Conectar a SQLLite
	db, err := sql.Open("sqlite3", `C:\Users\Nicolas\Desktop\Go\books.db`)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
	
	//Crear table si no exsite

	q := `
	CREATE TABLE IF NOT EXISTS books (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	author TEXT NOT NULL
	)
	`

	if _ , err := db.Exec(q) ;  err != nil  {
		log.Fatal(err.Error())
	}

	//Inyectar nuestras dependencias
	bookStore := store.New(db)
	bookService := service.New(bookStore)
	bookHandler := transport.New(bookService)


	//configurar rutas

	http.HandleFunc("/books" , bookHandler.HandleBooks)
	http.HandleFunc("/books/" , bookHandler.HandleBooksByID)

	fmt.Println("Servidor ejecutandose en puerto 8080")
	fmt.Println("Api endpoint")
	fmt.Println("	GET		/books			-Obtiene todos los libros")
	fmt.Println("	POST	/books			-Obtiene todos los libros")
	fmt.Println("	GET		/books/{id}		-Obtiene todos los libros")
	fmt.Println("	PUT		/books/{id}		-Obtiene todos los libros")
	fmt.Println("	DELETE	/books/{id}	-Obtiene todos los libros")

	//escuchar servidor

	log.Fatal(http.ListenAndServe(":8080" ,nil))



}
