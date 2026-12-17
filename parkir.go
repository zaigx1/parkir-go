package main

import (
	"fmt"
	"strings"
)

func main() {
	var (
		jenis, jamMasuk, jamKeluar, durasi int
		nama, ket, lagi                    string
		tarif, biaya, total                float64
	)

	for {
		// Input jenis kendaraan
		fmt.Println("Pilih Jenis Kendaraan")
		fmt.Println("1 = sepeda, 2 = motor, 3 = mobil")
		fmt.Scan(&jenis)

		for jenis < 1 || jenis > 3 {
			fmt.Println("Masukkan kendaraan yang valid")
			fmt.Println("1 = sepeda, 2 = motor, 3 = mobil")
			fmt.Scan(&jenis)
		}

		if jenis == 1 {
			nama = "Sepeda"
			tarif = 1000
		} else if jenis == 2 {
			nama = "Motor"
			tarif = 2000
		} else {
			nama = "Mobil"
			tarif = 3000
		}
		fmt.Println(nama)

		// Input jam masuk
		fmt.Println("Jam masuk parkir")
		fmt.Println("0-23")
		fmt.Scan(&jamMasuk)

		for jamMasuk < 0 || jamMasuk > 23 {
			fmt.Println("Masukkan jam yang valid")
			fmt.Println("0-23")
			fmt.Scan(&jamMasuk)
		}

		// Input jam keluar
		fmt.Println("Jam keluar parkir")
		fmt.Println("0-23")
		fmt.Scan(&jamKeluar)

		for jamKeluar < 0 || jamKeluar > 23 {
			fmt.Println("Masukkan jam yang valid")
			fmt.Println("0-23")
			fmt.Scan(&jamKeluar)
		}

		// Hitung durasi
		durasi = jamKeluar - jamMasuk
		if durasi <= 0 {
			durasi = 1
		}

		// Hitung biaya (belum ada diskon di pseudocode)
		ket = "Tidak ada"
		biaya = float64(durasi) * tarif
		total += biaya

		// Struk
		fmt.Println("===== STRUK PARKIR =====")
		fmt.Printf("Jenis  : %s\n", nama)
		fmt.Printf("Masuk  : %d:00\n", jamMasuk)
		fmt.Printf("Keluar : %d:00\n", jamKeluar)
		fmt.Printf("Durasi : %d jam\n", durasi)
		fmt.Printf("Tarif  : Rp %.0f/jam\n", tarif)
		fmt.Printf("Diskon : %s\n", ket)
		fmt.Println("--------------------------")
		fmt.Printf("Total  : Rp %.0f\n", biaya)
		fmt.Println("==========================")
		fmt.Println("Terima kasih, hati-hati!")

		fmt.Print("Kendaraan lagi? (y/n): ")
		fmt.Scan(&lagi)

		if strings.ToLower(lagi) != "y" {
			fmt.Printf("Total pendapatan: Rp %.0f\n", total)
			break
		}
		fmt.Println()
	}
}
