package main

import "fmt"

type barang struct { // STRUKTUR BARANG
	kategori string
	nama     string
	harga    int
}

func main() {
	fmt.Println("===========================")
	fmt.Println("SELAMAT DATANG DI TOKO KAMI")
	fmt.Println("===========================\n")

	fmt.Println("Daftar menu: \n")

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
	kategori := []string{"buah", "snack", "minuman"} // JENIS-JENIS KATEGORI DI DALAM LIST

	for _, k := range kategori { // UNTUK TABEL BAGIAN KEPALA
		fmt.Println("--- ", k, " ---")
		fmt.Printf("|  %-13s  |  %-7s  |\n", "NAMA", "HARGA")
		for _, b := range daftar { // UNTUK TABEL BAGIAN ISI
			if b.kategori == k {
				fmt.Printf("|  %-13s  |  %-7d  |\n", b.nama, b.harga)
			}
		}
		fmt.Println()
	}

	var totalHarga int // VARIABEL MENGHITUNG HASIL AKHIR SELURUH BELANJAAN

	for { // PERULANGAN

		// INPUT PEMBELIAN
		var nama, pilihan, opsi string
		var jumlah int

		fmt.Println("\nIngin beli apa? (buah/snack/minuman)")
		fmt.Print("(ketik 'n' kalau tidak jadi beli): ")
		fmt.Scan(&pilihan)

		if pilihan != "buah" && pilihan != "snack" && pilihan != "minuman" {
			fmt.Println("\nKategori tidak tersedia di list")
			continue
		}

		for _, b := range daftar {
			if b.kategori == pilihan {
				fmt.Printf("|  %-13s  |  %-7d  |\n", b.nama, b.harga)
			}
		}
		if pilihan == "n" {
			break
		}

		fmt.Print("Nama ", pilihan, ": ")
		fmt.Scan(&nama)

		fmt.Print("Jumlah ", pilihan, ": ")
		fmt.Scan(&jumlah)
		if jumlah < 0 {
			fmt.Println("\njumlah harus lebih dari nol\n")
			continue
		}

		// CEK BARANG APAKAH ADA DI DAFTAR?
		cariBarang := false
		for _, b := range daftar {
			if b.kategori == pilihan && b.nama == nama {
				cariBarang = true
				totalHarga += jumlah * b.harga // MENGHITUNG TOTAL HARGA
				break
			}
		}
		if !cariBarang {
			fmt.Println("\nBarang tidak valid / tidak di dalam daftar\nSilahkan isi sesuai daftar!\n")
			continue
		}

		fmt.Println("\nKamu membeli", jumlah, nama)
		fmt.Println("total sementara:", totalHarga)

		fmt.Print("Beli lagi? (y/n): ")
		fmt.Scan(&opsi)

		if opsi == "n" {
			break
		} else if opsi == "y" {
			continue
		}

	} // AKHIR LOOPING
	var uang int
	fmt.Println("\nTotal seluruh belanjaan:", totalHarga)
	fmt.Print("Uang kamu: ")
	fmt.Scan(&uang)

	// CEK UANG APAKAH CUKUP?
	if uang < totalHarga {
		fmt.Println("\nUang tidak cukup! kurang:", totalHarga-uang)
	} else {
		fmt.Println("Kembalian:", uang-totalHarga)
	}

	fmt.Println("\n== Terimakasih telah berbelanja disini :) ==\n")
}
