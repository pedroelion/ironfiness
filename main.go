package main

import (
	"log"
	"modulo/rotas" // Certifique-se de que "modulo" é o nome que está no seu go.mod
	"net/http"
	"os"
)

func main() {
	// Carrega as rotas
	rotas.CarregaRotas()

	// Tenta pegar a porta fornecida pelo servidor (Render)
	port := os.Getenv("PORT")
	if port == "" {
		// Se não tiver porta (rodando localmente), usa a 8000
		port = "8000"
	}

	log.Println("Servidor rodando na porta " + port)
	http.ListenAndServe(":"+port, nil)
}
