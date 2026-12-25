package main

import (
	"fmt"
	"strconv"
	"strings"
)

type barang struct { // STRUKTUR BARANG
	kategori string
	nama     string
	harga    int
}

// MEMBACA INPUT ANGKA, DIULANG KALAU BUKAN ANGKA
func bacaAngka(label string) int {
	var teks string
	for {
		fmt.Print(label)
		fmt.Scan(&teks)
		angka, err := strconv.Atoi(teks)
		if err == nil {
			return angka
		}
		fmt.Println("Harus diisi angka!")
	}
}

// MEMBACA INPUT TEKS, OTOMATIS JADI HURUF KECIL
func bacaTeks(label string) string {
	var teks string
	fmt.Print(label)
	fmt.Scan(&teks)
	return strings.ToLower(teks)
}

func main() {
	fmt.Println("===========================")
	fmt.Println("SELAMAT DATANG DI TOKO KAMI")
	fmt.Println("===========================")
	fmt.Println()
	fmt.Println("Daftar menu:")
	fmt.Println()

	daftar := []barang{ // LIST BARANG
		// === BUAH ===
		{kategori: "buah", nama: "apel", harga: 2000},
		{kategori: "buah", nama: "pisang", harga: 3000},
		{kategori: "buah", nama: "mangga", harga: 4000},
		{kategori: "buah", nama: "anggur", harga: 6000},

		// === SNACK ===
		{kategori: "snack", nama: "chitato", harga: 10000},
		{kategori: "snack", nama: "oreo", harga: 8500},
		{kategori: "snack", nama: "lays", harga: 7000},
		{kategori: "snack", nama: "qtela", harga: 12000},

		// === MINUMAN ===
		{kategori: "minuman", nama: "sprite", harga: 7000},
		{kategori: "minuman", nama: "cocacola", harga: 10000},
		{kategori: "minuman", nama: "fanta", harga: 5000},
		{kategori: "minuman", nama: "susu", harga: 4000},
	}
	kategori := []string{"buah", "snack", "minuman"} // JENIS KATEGORI

	for _, k := range kategori { // KEPALA TABEL
		fmt.Println("--- ", k, " ---")
		fmt.Printf("|  %-13s  |  %-7s  |\n", "NAMA", "HARGA")
		for _, b := range daftar { // ISI TABEL
			if b.kategori == k {
				fmt.Printf("|  %-13s  |  %-7d  |\n", b.nama, b.harga)
			}
		}
		fmt.Println()
	}

	var totalHarga int // TOTAL SELURUH BELANJAAN

	for { // PERULANGAN BELANJA
		fmt.Println("\nIngin beli apa? (buah/snack/minuman)")
		pilihan := bacaTeks("(ketik 'n' kalau tidak jadi beli): ")
		if pilihan == "n" {
			break
		}

		if pilihan != "buah" && pilihan != "snack" && pilihan != "minuman" {
			fmt.Println("\nKategori tidak tersedia di list")
			continue
		}

		for _, b := range daftar {
			if b.kategori == pilihan {
				fmt.Printf("|  %-13s  |  %-7d  |\n", b.nama, b.harga)
			}
		}

		nama := bacaTeks("Nama " + pilihan + ": ")

		jumlah := bacaAngka("Jumlah " + pilihan + ": ")
		if jumlah <= 0 {
			fmt.Println("\nJumlah harus lebih dari nol")
			continue
		}

		// CEK APAKAH BARANG ADA DI DAFTAR
		cariBarang := false
		for _, b := range daftar {
			if b.kategori == pilihan && b.nama == nama {
				cariBarang = true
				totalHarga += jumlah * b.harga
				break
			}
		}
		if !cariBarang {
			fmt.Println("\nBarang tidak valid / tidak di dalam daftar")
			fmt.Println("Silakan isi sesuai daftar!")
			continue
		}

		fmt.Println("\nKamu membeli", jumlah, nama)
		fmt.Println("Total sementara:", totalHarga)

		if bacaTeks("Beli lagi? (y/n): ") == "n" {
			break
		}
	} // AKHIR PERULANGAN

	if totalHarga == 0 {
		fmt.Println("\nTidak ada barang yang dibeli, terima kasih sudah datang")
		return
	}

	fmt.Println("\nTotal seluruh belanjaan:", totalHarga)

	// CEK APAKAH UANG CUKUP
	for {
		uang := bacaAngka("Uang kamu: ")
		if uang >= totalHarga {
			fmt.Println("Kembalian:", uang-totalHarga)
			break
		}
		fmt.Println("Uang tidak cukup! Kurang:", totalHarga-uang)
	}

	fmt.Println("\n== Terima kasih telah berbelanja di sini :) ==")
}
