package main

import "fmt"

func main() {
	var ulang string = "y"
	var valid bool

	for ulang == "y" || ulang == "Y" {
		var pilihan int
		var celcius, hasil float64
		valid = false

		// 1. Validasi Pilihan Menu
		for !valid {
			fmt.Println("\nCONVERTER SUHU by UlRich")
			fmt.Println("1. Celcius ke Fahrenheit")
			fmt.Println("2. Celcius ke Kelvin")
			fmt.Println("3. Celcius ke Reamur")
			fmt.Print("Pilih konversi (1-3): ")
			_, err := fmt.Scan(&pilihan)

			if err == nil && (pilihan >= 1 && pilihan <= 3) {
				valid = true
			} else {
				var buang string
				fmt.Scanln(&buang)
				fmt.Println("[Error] Pilihan tidak valid! Masukkan angka 1, 2, atau 3.")
			}
		}

		// 2. Validasi Input Suhu (tidak boleh di bawah nol mutlak -273.15 C)
		fmt.Print("Masukkan suhu dalam Celcius: ")
		for {
			_, err := fmt.Scan(&celcius)
			if err == nil && celcius >= -273.15 {
				break
			}
			var buang string
			fmt.Scanln(&buang)
			fmt.Print("[Error] Input harus angka >= -273.15! Masukkan ulang: ")
		}

		// 3. Proses Hitung & Cetak Hasil
		if pilihan == 1 {
			hasil = (celcius * 9.0 / 5.0) + 32.0
			fmt.Printf("Hasil: %.2f C = %.2f Fahrenheit\n", celcius, hasil)
		} else if pilihan == 2 {
			hasil = celcius + 273.15
			fmt.Printf("Hasil: %.2f C = %.2f Kelvin\n", celcius, hasil)
		} else {
			hasil = celcius * 4.0 / 5.0
			fmt.Printf("Hasil: %.2f C = %.2f Reamur\n", celcius, hasil)
		}

		fmt.Print("\nHitung lagi? (y/n): ")
		fmt.Scan(&ulang)
	}

	fmt.Println("Program selesai.")
}
