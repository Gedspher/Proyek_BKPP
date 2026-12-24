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
	produk := [40]Produk{
		//1. Sembako
		{"Beras 5 kg", 81500, 120, "pcs", 0},
		{"Minyak Goreng 1 L", 22700, 200, "pcs", 0},
		{"Gula Pasir 1 kg", 19450, 150, "pcs", 0},
		{"Telur Ayam 1 kg", 28750, 100, "kg", 0},
		{"Tepung Terigu 1 kg", 13000, 80, "pcs", 0},
		// 2. Minuman
		{"Air Mineral 600 ml", 3500, 600, "pcs", 0},
		{"Teh Botol 450 ml", 6500, 300, "pcs", 0},
		{"Kopi Sachet", 2000, 400, "pcs", 0},
		{"Susu UHT 250 ml", 7500, 250, "pcs", 0},
		{"Minuman Soda 390 ml", 6000, 180, "pcs", 0},
		// 3. Makanan Instan
		{"Mie Instan Goreng", 3300, 800, "pcs", 0},
		{"Mie Instan Kuah", 3000, 700, "pcs", 0},
		{"Bubur Instan", 3000, 120, "pcs", 0},
		{"Sarden Kaleng", 12000, 90, "pcs", 0},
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

	kategori := [8]string{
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
		var opsi int

		fmt.Println("\n" + garis)
		fmt.Printf("| %-48s |\n", "        SELAMAT DATANG DI LAVERDA MARKET!")
		fmt.Println(garis)
		fmt.Printf("| %-48s |\n", "             MENU UTAMA MINIMARKET")
		fmt.Println(garisMenu)
		fmt.Printf("| %-14s | %-14s | %-14s |\n",
			"1. Cek Stok", "2. List Harga", "3. Kasir")
		fmt.Println(garisMenu)
		fmt.Printf("| %-14s | %-14s | %-14s |\n",
			"4. Bayar", "0. Keluar", "")
		fmt.Println(garisMenu)

		fmt.Print("Pilih Opsi: ")
		if _, err := fmt.Scan(&opsi); err != nil {
			return
		}

		switch opsi {
		case 1:
			fmt.Println("\n" + garis)
			fmt.Printf("| %-48s |\n", "                MENU CEK STOK")
			fmt.Println(garis)
			fmt.Printf("| %-48s |\n", "                PILIH KATEGORI")
			fmt.Println(garis)

			for _, k := range kategori {
				fmt.Printf("| %-48s |\n", k)
			}

			fmt.Printf("| %-48s |\n", "0. Kembali")
			fmt.Println(garis)
			fmt.Print("Pilih kategori: ")

			var pilih int
			if _, err := fmt.Scan(&pilih); err != nil {
				return
			}

			if pilih == 0 {
				continue
			}

			if pilih < 1 || pilih > len(kategori) {
				fmt.Println("Kategori tidak valid!")
				continue
			}

			awal := (pilih - 1) * 5
			akhir := awal + 5

			fmt.Println("\n" + garis)
			fmt.Printf("| %-48s |\n", "              DAFTAR STOK PRODUK")
			fmt.Println(garis)
			fmt.Printf("| %-48s |\n", kategori[pilih-1])
			fmt.Println(garisStok)

			fmt.Printf("|%-4s|%-26s|%-7s|%-10s|\n",
				"No", "Nama Produk", "Stok", "Satuan")

			fmt.Println(garisStok)

			for i := awal; i < akhir; i++ {
				fmt.Printf("|%-4d|%-26s|%7d|%-10s|\n",
					i+1,
					produk[i].Nama,
					produk[i].Stok,
					produk[i].Satuan)
			}

			fmt.Println(garisStok)
			fmt.Print("Ketik 0 untuk kembali ke menu utama: ")
			var kembali int
			fmt.Scan(&kembali)

		case 2:
			fmt.Println("\n" + garis)
			fmt.Printf("| %-48s |\n", "               MENU LIST HARGA")
			fmt.Println(garis)
			fmt.Printf("| %-48s |\n", "                PILIH KATEGORI")
			fmt.Println(garis)

			for _, k := range kategori {
				fmt.Printf("| %-48s |\n", k)
			}

			fmt.Printf("| %-48s |\n", "0. Kembali")
			fmt.Println(garis)
			fmt.Print("Pilih kategori: ")

			var pilih int
			if _, err := fmt.Scan(&pilih); err != nil {
				return
			}

			if pilih == 0 {
				continue
			}

			if pilih < 1 || pilih > len(kategori) {
				fmt.Println("Kategori tidak valid!")
				continue
			}

			awal := (pilih - 1) * 5
			akhir := awal + 5

			fmt.Println("\n" + garis)
			fmt.Printf("| %-48s |\n", "DAFTAR HARGA PRODUK")
			fmt.Println(garis)
			fmt.Printf("| %-48s |\n", kategori[pilih-1])
			fmt.Println(garisHarga)

			fmt.Printf("|%-4s|%-26s|%-10s|%-7s|\n",
				"No", "Nama Produk", "Harga", "Satuan")

			fmt.Println(garisHarga)

			for i := awal; i < akhir; i++ {
				harga := fmt.Sprintf("Rp%d", produk[i].Harga)

				fmt.Printf("|%-4d|%-26s|%-10s|%-7s|\n",
					i+1,
					produk[i].Nama,
					harga,
					produk[i].Satuan)
			}

			fmt.Println(garisHarga)

			fmt.Print("Ketik 0 untuk kembali ke menu utama: ")
			var kembali int
			if _, err := fmt.Scan(&kembali); err != nil {
				return
			}

		case 3:
			halaman := 0

			for {
				// Clear the terminal screen
				fmt.Print("\033[H\033[2J")

				awal := halaman * 5
				akhir := awal + 5

				// Product browser
				fmt.Println(garis)
				fmt.Printf("| %-48s |\n", "                  MENU KASIR")
				fmt.Println(garis)
				fmt.Printf("| %-48s |\n", kategori[halaman])
				fmt.Println(garisHarga)

				fmt.Printf("|%-4s|%-26s|%-10s|%-7s|\n",
					"No", "Nama Produk", "Harga", "Stok")

				fmt.Println(garisHarga)

				for i := awal; i < akhir; i++ {
					harga := fmt.Sprintf("Rp%d", produk[i].Harga)

					fmt.Printf("|%-4d|%-26s|%-10s|%-7d|\n",
						i-awal+1,
						produk[i].Nama,
						harga,
						produk[i].Stok-produk[i].Beli)
				}

				fmt.Println(garisHarga)

				// Navigation
				fmt.Printf("| %-48s |\n", "N. Next kategori")
				fmt.Printf("| %-48s |\n", "P. Previous kategori")
				fmt.Printf("| %-48s |\n", "Q. Kembali ke menu utama")
				fmt.Println(garis)

				// Shopping basket stays below the product list
				tampilKeranjang(produk)

				fmt.Print("Pilih produk (1-5), N, P, atau Q: ")

				var pilihan string
				if _, err := fmt.Scan(&pilihan); err != nil {
					return
				}

				switch pilihan {
				case "n", "N":
					if halaman < len(kategori)-1 {
						halaman++
					} else {
						halaman = 0
					}

				case "p", "P":
					if halaman > 0 {
						halaman--
					} else {
						halaman = len(kategori) - 1
					}

				case "q", "Q":
					break

				default:
					// Select a product on the current page
					nomor := 0

					switch pilihan {
					case "1":
						nomor = 1
					case "2":
						nomor = 2
					case "3":
						nomor = 3
					case "4":
						nomor = 4
					case "5":
						nomor = 5
					default:
						fmt.Println("Pilihan tidak valid!")
						fmt.Scanln()
						continue
					}

					index := awal + nomor - 1

					fmt.Println("Produk:", produk[index].Nama)
					fmt.Printf("Harga: Rp%d\n", produk[index].Harga)
					fmt.Print("Jumlah beli: ")

					var jumlah int
					if _, err := fmt.Scan(&jumlah); err != nil {
						return
					}

					if jumlah <= 0 || jumlah > produk[index].Stok-produk[index].Beli {
						fmt.Println("Jumlah tidak valid atau stok tidak cukup!")
						fmt.Scanln()
						continue
					}

					// Add to the shared basket
					produk[index].Beli += jumlah
					continue
				}

				// Exit the cashier browser
				if pilihan == "q" || pilihan == "Q" {
					break
				}
			}

		case 4:
			total := 0

			// Hitung total belanja
			for _, p := range produk {
				total += p.Harga * p.Beli
			}

			if total == 0 {
				fmt.Println("Keranjang belanja masih kosong!")
				continue
			}

			// =========================
			// MENU BAYAR
			// =========================

			fmt.Println("\n" + garis)
			fmt.Printf("| %-48s |\n", "                  MENU BAYAR")
			fmt.Println(garis)

			tampilKeranjang(produk)

			// =========================
			// DETAIL BELANJA
			// =========================

			fmt.Println(garisTambah)
			fmt.Printf("|%-26s|%-7s|%-15s|\n",
				"Nama Produk", "Jumlah", "Subtotal")
			fmt.Println(garisTambah)

			for _, p := range produk {
				if p.Beli > 0 {
					fmt.Printf("|%-26s|%-7d|%-15s|\n",
						p.Nama,
						p.Beli,
						fmt.Sprintf("Rp%d", p.Harga*p.Beli))
				}
			}

			fmt.Println(garisTambah)

			fmt.Printf("Total Pembayaran: Rp%d\n", total)

			// =========================
			// INPUT PEMBAYARAN
			// =========================

			var uang int

			for {
				fmt.Print("Masukkan uang (0 = batal): ")

				var input string

				if _, err := fmt.Scan(&input); err != nil {
					return
				}

				var nominal int
				var sisa string

				n, _ := fmt.Sscanf(input, "%d%s", &nominal, &sisa)

				if n != 1 || nominal < 0 {
					fmt.Println("Masukkan angka yang valid!")
					continue
				}

				if nominal == 0 {
					break
				}

				if nominal < total {
					fmt.Println("Uang tidak cukup!")
					continue
				}

				uang = nominal
				break
			}

			// Batal pembayaran
			if uang == 0 {
				fmt.Println("Pembayaran dibatalkan.")
				continue
			}

			// Hitung kembalian
			kembalian := uang - total

			// =========================
			// STRUK PEMBAYARAN
			// =========================

			fmt.Println("\n" + garis)

			fmt.Printf("| %-48s |\n",
				"            STRUK LAVERDA MARKET")

			fmt.Printf("| %-48s |\n",
				"               BUKTI PEMBAYARAN")

			fmt.Println(garisStruk)

			// Judul tabel
			fmt.Printf("|%-21s|%-5s|%-10s|%-11s|\n",
				"Nama Produk",
				"Qty",
				"Harga",
				"Subtotal")

			fmt.Println(garisStruk)

			// Daftar produk yang dibeli
			for _, p := range produk {
				if p.Beli > 0 {
					nama := []rune(p.Nama)
					namaAwal := nama

					if len(nama) > 21 {
						namaAwal = nama[:21]
					}

					fmt.Printf("|%-21s|%-5d|%-10s|%-11s|\n",
						string(namaAwal),
						p.Beli,
						fmt.Sprintf("Rp%d", p.Harga),
						fmt.Sprintf("Rp%d", p.Harga*p.Beli))

					// Lanjutkan nama produk yang panjang
					if len(nama) > 21 {
						fmt.Printf("|%-21s|%-5s|%-10s|%-11s|\n",
							string(nama[21:]), "", "", "")
					}
				}
			}

			// =========================
			// TOTAL DAN KEMBALIAN
			// =========================

			fmt.Println(garisTotal)

			fmt.Printf("|%-38s|%11s|\n",
				"Total",
				fmt.Sprintf("Rp%d", total))

			fmt.Printf("|%-38s|%11s|\n",
				"Tunai",
				fmt.Sprintf("Rp%d", uang))

			fmt.Printf("|%-38s|%11s|\n",
				"Kembalian",
				fmt.Sprintf("Rp%d", kembalian))

			fmt.Println(garisTotal)

			fmt.Printf("| %-48s |\n",
				"          TERIMA KASIH TELAH BERBELANJA")

			fmt.Println(garis)

			// =========================
			// UPDATE STOK
			// =========================

			for i := range produk {
				produk[i].Stok -= produk[i].Beli
				produk[i].Beli = 0
			}

			// Kembali ke menu utama
			fmt.Print("Ketik 0 untuk kembali ke menu utama: ")

			var kembali string

			if _, err := fmt.Scan(&kembali); err != nil {
				return
			}

		case 0:
			fmt.Println("Terima kasih telah berbelanja!")
			return

		default:
			fmt.Println("\n" + garis)

			for y := 0; y < 21; y++ {
				fmt.Print("|    ")

				for x := 0; x < 41; x++ {
					if (x >= 2*y-2 && x <= 2*y+2) ||
						(x >= 40-2*y-2 && x <= 40-2*y+2) {
						fmt.Print("X")
					} else {
						fmt.Print(" ")
					}
				}

				fmt.Println("     |")
			}

			fmt.Println(garis)
			fmt.Printf("| %-48s |\n", "               MENU TIDAK VALID!")
			fmt.Println(garis)
		}
	}
}

func tampilKeranjang(produk [40]Produk) {
	garis := "|--------------------------------------------------|"

	fmt.Println(garis)
	fmt.Printf("| %-48s |\n", "               KERANJANG BELANJA")
	fmt.Println(garis)

	total := 0
	kosong := true

	for _, p := range produk {
		if p.Beli > 0 {
			kosong = false

			subtotal := p.Harga * p.Beli
			total += subtotal

			barang := fmt.Sprintf("%s x%d = Rp%d",
				p.Nama, p.Beli, subtotal)

			fmt.Printf("| %-48s |\n", barang)
		}
	}

	if kosong {
		fmt.Printf("| %-48s |\n", "Keranjang masih kosong.")
	}

	fmt.Println(garis)
	fmt.Printf("| %-48s |\n", fmt.Sprintf("TOTAL: Rp%d", total))
	fmt.Println(garis)
}
