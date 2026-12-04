package main

import (
	"fmt"
	"net/http"
	"os"
)

func inicio(w http.ResponseWriter, r *http.Request) {
	nombre := os.Getenv("HOSTNAME")

	if nombre == "" {
		nombre = "local"
	}

	fmt.Fprintf(w, "Hola desde el pod %s\n", nombre)

}

func main() {
	http.HandleFunc("/", inicio)

	puerto := "8080"

	fmt.Println("Servidor iniciado en el puerto", puerto)

	err := http.ListenAndServe(":"+puerto, nil)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
