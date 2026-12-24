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
		{"Beras 5 kg", 81500, 120, "pcs", 0},
		{"Minyak Goreng 1 L", 22700, 200, "pcs", 0},
		{"Gula Pasir 1 kg", 19450, 150, "pcs", 0},
		{"Telur Ayam 1 kg", 28750, 100, "kg", 0},
		{"Tepung Terigu 1 kg", 13000, 80, "pcs", 0},
		// 2. Minuman
		{"Air Mineral 600 ml", 3500, 600, "pcs", 0},
		{"Teh Botol 450 ml", 6500,  300, "pcs", 0},
		{"Kopi Sachet", 2000, 400, "pcs", 0},
		{"Susu UHT 250 ml", 7500, 250, "pcs", 0},
		{"Minuman Soda 390 ml", 6000, 180, "pcs", 0},
		// 3. Makanan Instan
		{"Mie Instan Goreng", 3300, 800, "pcs", 0},
		{"Mie Instan Kuah", 3000, 700, "pcs", 0},
		{"Bubur Instan", 3000, 120, "pcs", 0},
		{"Sarden Kaleng", 12000,  90, "pcs", 0},
		{"Nugget Beku 500 g", 45000, 60, "pcs", 0},
		// 4. Snack
		{"Cheetos", 8000, 250, "pcs", 0},
		{"Oreo", 9000, 300, "pcs", 0},
		{"Tango", 9000, 280, "pcs", 0},
		{"Permen", 5000, 400, "pcs", 0},
		{"Chiki Ball", 7000, 150, "pcs", 0},
		// 5. Bumbu Dapur
		{"Kecap Manis 275 ml", 11000, 130, "pcs", 0},
		{"Saus Sambal 275 ml", 9900, 110, "pcs", 0},
		{"Garam Dapur", 4000, 140, "pcs", 0},
		{"Penyedap Rasa Sachet", 500, 350, "pcs", 0},
		{"Bumbu Instan", 7000, 200, "pcs", 0},
		// 6. Perlengkapan Mandi
		{"Sabun Mandi Batang", 4500, 200, "pcs", 0},
		{"Sampo Sachet", 1000, 450, "pcs", 0},
		{"Pasta Gigi 75 g", 9000, 150, "pcs", 0},
		{"Sikat Gigi", 5000, 100, "pcs", 0},
		{"Tisu Gulung", 4000, 180, "pcs", 0},
		// 7. Kebutuhan Rumah Tangga
		{"Deterjen Bubuk 800 g", 22000, 120, "pcs", 0},
		{"Sabun Cuci Piring 400 ml", 9000, 130, "pcs", 0},
		{"Pembersih Lantai", 12000, 70, "pcs", 0},
		{"Pewangi Pakaian", 12000, 90, "pcs", 0},
		{"Kantong Plastik Sampah", 15000, 100, "pack", 0},
		// 8. Lain-lain
		{"Baterai AA", 17000, 80, "pack", 0},
		{"Korek Api", 3000, 120, "pcs", 0},
		{"Pulsa Voucher 10 ribu", 12000, 100, "pcs", 0},
		{"Obat Sakit Kepala", 3000, 60, "pcs", 0},
		{"Plester Luka", 10500, 50, "pack", 0},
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
		fmt.Println("\n" + garis)
		fmt.Printf("| %-48s |\n", "SELAMAT DATANG DI LAVERDA MARKET!")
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
