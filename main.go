// Toko Online UMKM — seri tutorial bikin website dari nol dengan bantuan AI.
// Episode 1: server HTTP pertama.
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Kalau ada yang buka alamat website kita, jawab dengan teks ini.
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Halo! Website TokoKu sedang dibangun.")
	})

	log.Println("Server jalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
