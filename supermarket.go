package main

import "fmt"

type Produk struct {
	Nama   string
	Harga  int
	Stok   int
	Satuan string
	Beli   int
}

func main() {
	produk := [40]Produk{ //ini variabel produk gak di pakai di bawah makanya error, plus ini juga perlu di perbaiki uhh arahnya kan harusnya (nama, harga, stok ssatuan, beli | sedangkan ini nama, stok, harga, satuan, beli)
		//1. Sembako
		{"Beras 5 kg", 120, 81500, "pcs", 0},
		{"Minyak Goreng 1 L", 200, 22700, "pcs", 0},
		{"Gula Pasir 1 kg", 150, 19450, "pcs", 0},
		{"Telur Ayam 1 kg", 100, 28750, "kg", 0},
		{"Tepung Terigu 1 kg", 80, 13000, "pcs", 0},
		// 2. Minuman
		{"Air Mineral 600 ml", 600, 3500, "pcs", 0},
		{"Teh Botol 450 ml", 300, 6500, "pcs", 0},
		{"Kopi Sachet", 400, 2000, "pcs", 0},
		{"Susu UHT 250 ml", 250, 7500, "pcs", 0},
		{"Minuman Soda 390 ml", 180, 6000, "pcs", 0},
		// 3. Makanan Instan
		{"Mie Instan Goreng", 800, 3300, "pcs", 0},
		{"Mie Instan Kuah", 700, 3000, "pcs", 0},
		{"Bubur Instan", 120, 3000, "pcs", 0},
		{"Sarden Kaleng", 90, 12000, "pcs", 0},
		{"Nugget Beku 500 g", 60, 45000, "pcs", 0},
		// 4. Snack
		{"Cheetos", 250, 8000, "pcs", 0},
		{"Oreo", 300, 9000, "pcs", 0},
		{"Tango", 280, 9000, "pcs", 0},
		{"Permen", 400, 500, "pcs", 0},
		{"Chiki Ball", 150, 7000, "pcs", 0},
		// 5. Bumbu Dapur
		{"Kecap Manis 275 ml", 130, 11000, "pcs", 0},
		{"Saus Sambal 275 ml", 110, 9900, "pcs", 0},
		{"Garam Dapur", 140, 4000, "pcs", 0},
		{"Penyedap Rasa Sachet", 350, 500, "pcs", 0},
		{"Bumbu Instan", 200, 7000, "pcs", 0},
		// 6. Perlengkapan Mandi
		{"Sabun Mandi Batang", 200, 4500, "pcs", 0},
		{"Sampo Sachet", 450, 1000, "pcs", 0},
		{"Pasta Gigi 75 g", 150, 9000, "pcs", 0},
		{"Sikat Gigi", 100, 5000, "pcs", 0},
		{"Tisu Gulung", 180, 4000, "pcs", 0},
		// 7. Kebutuhan Rumah Tangga
		{"Deterjen Bubuk 800 g", 120, 22000, "pcs", 0},
		{"Sabun Cuci Piring 400 ml", 130, 9000, "pcs", 0},
		{"Pembersih Lantai", 70, 12000, "pcs", 0},
		{"Pewangi Pakaian", 90, 12000, "pcs", 0},
		{"Kantong Plastik Sampah", 100, 15000, "pak", 0},
		// 8. Lain-lain
		{"Baterai AA", 80, 17000, "pack", 0},
		{"Korek Api", 120, 3000, "pcs", 0},
		{"Pulsa Voucher 10 ribu", 100, 12000, "pcs", 0},
		{"Obat Sakit Kepala", 60, 3000, "pcs", 0},
		{"Plester Luka", 50, 10500, "pack", 0},
	}

	kategori := [8]string{ //ini variabbel kategori juga gak di mention di bawah makanya error, bagian ini juga perlu kategori buat exit biar bisa di run programnya
		"1. Sembako",
		"2. Minuman",
		"3. Makanan Instan",
		"4. Snack",
		"5. Bumbu Dapur",
		"6. Perlengkapan Mandi",
		"7. Kebutuhan Rumah Tangga",
		"8. Lain-lain",
	}
	garis := "|--------------------------------------------------|"
	garisMenu := "|----------------|----------------|----------------|"
	garisStok := "|----|--------------------------|-------|----------|"
	garisHarga := "|----|--------------------------|----------|-------|"
	garisTambah := "|--------------------------|-------|---------------|"
	garisStruk := "|---------------------|-----|----------|-----------|"
	garisTotal := "|--------------------------------------|-----------|"

	for {
		var menu int
		var menu int //ini harusnya cuman ada satu var menu int
		fmt.Println("\n" + garis)
		fmt.Println(garis)
		fmt.Printf("| %-48s |\n", "             MENU UTAMA MINIMARKET")
		fmt.Println(garisMenu)
		fmt.Printf("| %-14s | %-14s | %-14s |\n", "1. Cek Stok", "2. List Harga", "3. Kasir")
		fmt.Println(garisMenu)
		fmt.Printf("| %-14s | %-14s | %-14s |\n", "4. Bayar", "0. Keluar", "")
		fmt.Println(garisMenu)
		fmt.Print("Pilih menu: ")
		fmt.Scan(&menu)
	}
}
