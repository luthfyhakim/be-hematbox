package main

import (
	"log"
	"os"
)

func main() {
	// Kode ini akan mencetak direktori kerja saat ini lalu berhenti.
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatal("Tidak bisa mendapatkan working directory:", err)
	}

	log.Println("--- JAWABAN FINAL ---")
	log.Println("PROGRAM INI SEBENARNYA BERJALAN DI DALAM FOLDER:", cwd)
	log.Println("--- SEHARUSNYA DIA BERJALAN DI: E:\\HematBox\\Web-HematBox-backend\\be ---")
}