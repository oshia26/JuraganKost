package main

import "fmt"

type Kamar struct {
	Nomor    string
	Harga    int
	Penghuni string
	IsIsi    bool
}

var daftarKamar []Kamar

/* == JURAGAN KOST == */
/* Aplikasi CLI sederhana untuk mengelola kost-kostan. */
/* Fitur:
   1. Lihat status kamar
   2. Check-in penghuni baru
   3. Check-out penghuni
   4. Modifikasi harga kamar
   5. Tambah kamar
   6. Hapus kamar
*/
/* by kelompok 2 */
func main() {
	isiDataAwal()

	pilihan := 0
	// --- PERULANGAN UTAMA (FOR) ---
	for pilihan != 7 {
		bersihkanLayar()
		tampilkanMenu()

		fmt.Print("Pilih menu (1-7): ")
		fmt.Scan(&pilihan) // Input angka biasa

		// --- PERCABANGAN (SWITCH) ---
		switch pilihan {
		case 1:
			lihatKamar()
		case 2:
			checkIn()
		case 3:
			checkOut()
		case 4:
			modif_harga_kamar()
		case 5:
			tambah_kamar()
		case 6:
			hapus_kamar()
		case 7:
			fmt.Println("Makasih juragan! Semoga cuan terus.")
		default:
			fmt.Println("Input salah bos. Pilih 1 sampai 7 aja.")
			tahanLayar()
		}
	}
}

// --- LOGIKA: DATA AWAL ---
func isiDataAwal() {
	// Kita 'append' manual data kamar ke slice
	daftarKamar = append(daftarKamar, Kamar{Nomor: "A1", Harga: 500000, IsIsi: false})
	daftarKamar = append(daftarKamar, Kamar{Nomor: "A2", Harga: 500000, IsIsi: false})
	daftarKamar = append(daftarKamar, Kamar{Nomor: "B1", Harga: 800000, IsIsi: false})
	daftarKamar = append(daftarKamar, Kamar{Nomor: "B2", Harga: 800000, IsIsi: false})
	daftarKamar = append(daftarKamar, Kamar{Nomor: "VIP", Harga: 1500000, IsIsi: false})
}

// Tambah kamar baru
func tambah_kamar() {
	var inputNomor string
	var inputHarga int

	fmt.Println("\n=== TAMBAH KAMAR ===")
	// Tampilkan daftar kamar
	lihatKamarSederhana()
	fmt.Println("Masukkan nomor kamar: ")
	fmt.Scan(&inputNomor)

	if cekStringSama(inputNomor, "") {
		fmt.Println("Nomor kamar tidak boleh kosong, penambahan dibatalkan")
		tahanLayar()
		return
	}
	fmt.Println("Masukkan harga kamar: ")
	fmt.Scan(&inputHarga)
	if inputHarga <= 0 {
		fmt.Println("Harga kamar harus lebih dari 0, penambahan dibatalkan")
		tahanLayar()
		return
	}
	// Cek apakah nomor kamar sudah ada
	for i := 0; i < len(daftarKamar); i++ {
		// cek nomor kamar sama atau tidak
		if cekStringSama(daftarKamar[i].Nomor, inputNomor) {
			fmt.Println("Nomor kamar sudah ada, penambahan dibatalkan")
			tahanLayar()
			return
		}
	}
	// Tambah kamar ke daftarKamar
	daftarKamar = append(daftarKamar, Kamar{Nomor: inputNomor, Harga: inputHarga, IsIsi: false})
	fmt.Println("Kamar berhasil ditambahkan")
	fmt.Println("Nomor:", inputNomor, "Harga:", inputHarga)
	tahanLayar()
}

// Hapus kamar
func hapus_kamar() {
	var inputNomor string
	fmt.Println("\n=== HAPUS KAMAR ===")
	// Tampilkan daftar kamar
	lihatKamarSederhana()
	fmt.Println("Masukkan nomor kamar yang akan dihapus: ")
	fmt.Scan(&inputNomor)
	// Cek dan hapus kamar
	for i := 0; i < len(daftarKamar); i++ {
		// cek nomor kamar sama atau tidak
		if cekStringSama(daftarKamar[i].Nomor, inputNomor) {
			if daftarKamar[i].IsIsi {
				fmt.Println("Kamar sedang diisi, tidak dapat dihapus")
				tahanLayar()
				return
			}
			// konfirmasi penghapusan
			fmt.Println("Menghapus kamar: ", daftarKamar[i].Nomor+"? (y/n)")
			var konfirmasi string
			fmt.Scan(&konfirmasi)
			if konfirmasi != "y" && konfirmasi != "Y" {
				fmt.Println("Penghapusan kamar dibatalkan")
				tahanLayar()
				return
			}
			// hapus kamar dari slice
			daftarKamar = append(daftarKamar[:i], daftarKamar[i+1:]...)
		}
	}
	fmt.Println("Kamar berhasil dihapus")
	tahanLayar()
}
func modif_harga_kamar() {
	bersihkanLayar()
	fmt.Println("\n=== MODIFIKASI HARGA KAMAR ===")
	// Tampilkan daftar kamar
	lihatKamarSederhana()
	var inputNomor string
	var inputHarga int
	fmt.Println("Pilih nomor kamar yang akan diubah harganya:")
	fmt.Scan(&inputNomor)
	fmt.Println("Harga kamar baru: ")
	fmt.Scan(&inputHarga)
	// Cek dan modifikasi harga kamar
	for i := 0; i < len(daftarKamar); i++ {
		// cek nomor kamar sama atau tidak
		if cekStringSama(daftarKamar[i].Nomor, inputNomor) {
			// konfirmasi modifikasi
			fmt.Println("Konfirmasi modifikasi harga kamar? (y/n)")
			var konfirmasi string
			fmt.Scan(&konfirmasi)
			if konfirmasi != "y" && konfirmasi != "Y" {
				fmt.Println("Modifikasi harga kamar dibatalkan")
				tahanLayar()
				return
			}
			// compare harga lama dan baru
			fmt.Println("Harga lama:", daftarKamar[i].Harga)
			daftarKamar[i].Harga = inputHarga
			fmt.Println("Harga baru:", daftarKamar[i].Harga)
			break
		}
	}
	fmt.Println("Harga kamar berhasil diubah")
	tahanLayar()
}

// --- LOGIKA: MENU 1 (LIHAT KAMAR) ---
func lihatKamar() {
	bersihkanLayar()
	fmt.Println("=== STATUS KAMAR KOST ===")

	// --- PERULANGAN (FOR RANGE) ---
	// Kita loop satu per satu data di slice 'daftarKamar'
	for i := 0; i < len(daftarKamar); i++ {
		k := daftarKamar[i] // Ambil data kamar ke-i

		status := "KOSONG"
		if k.IsIsi == true {
			status = "ISI (" + k.Penghuni + ")"
		}

		// Print biasa pake Printf biar rapi
		fmt.Printf("%s - Rp%d - %s\n", k.Nomor, k.Harga, status)
	}
	tahanLayar()
}

// --- LOGIKA: MENU 2 (CHECK IN) ---
func checkIn() {
	var inputNomor string
	var inputNama string

	fmt.Println("\n=== CHECK IN PENGHUNI BARU ===")
	lihatKamarSederhana() // Nampilin list biar user gampang milih

	fmt.Print("\nMasukkan Nomor Kamar: ")
	fmt.Scan(&inputNomor)

	// --- LOGIKA PENCARIAN (SEARCHING) ---
	// Kita cari index kamar yang nomornya cocok sama input
	indexDitemukan := -1

	for i := 0; i < len(daftarKamar); i++ {
		// Kita pake fungsi manual 'cekStringSama' karena ga boleh pake library
		if cekStringSama(daftarKamar[i].Nomor, inputNomor) {
			indexDitemukan = i
			break // Ketemu! Stop looping.
		}
	}

	// --- VALIDASI (ROBUSTNESS) ---
	if indexDitemukan == -1 {
		fmt.Println("❌ Kamar ga ketemu bos!")
	} else {
		// Cek apakah kamar udah isi?
		if daftarKamar[indexDitemukan].IsIsi == true {
			fmt.Println("❌ Waduh, kamar itu udah ada orangnya!")
		} else {
			// Kalau kosong, baru kita isi
			fmt.Print("Masukkan Nama Penghuni (Tanpa_Spasi): ")
			fmt.Scan(&inputNama)

			// Update data di slice
			daftarKamar[indexDitemukan].Penghuni = inputNama
			daftarKamar[indexDitemukan].IsIsi = true
			fmt.Println("✅ Berhasil check-in!")
		}
	}
	tahanLayar()
}

// --- LOGIKA: MENU 3 (CHECK OUT) ---
func checkOut() {
	var inputNomor string

	fmt.Println("\n=== CHECK OUT & BAYAR ===")
	lihatKamarSederhana()

	fmt.Print("\nMasukkan Nomor Kamar yang mau keluar: ")
	fmt.Scan(&inputNomor)

	indexDitemukan := -1
	for i := 0; i < len(daftarKamar); i++ {
		if cekStringSama(daftarKamar[i].Nomor, inputNomor) {
			indexDitemukan = i
			break
		}
	}

	if indexDitemukan == -1 {
		fmt.Println("❌ Kamar ga ada di database.")
	} else {
		// Cek apa bener ada orangnya?
		if daftarKamar[indexDitemukan].IsIsi == false {
			fmt.Println("❌ Lah? Kamarnya emang kosong kok.")
		} else {
			// Hitung Denda (Logika Matematika + Percabangan)
			harga := daftarKamar[indexDitemukan].Harga
			fmt.Printf("Harga Kamar: Rp%d\n", harga)

			var telatBayar string
			fmt.Print("Apakah telat bayar? (y/n): ")
			fmt.Scan(&telatBayar)

			denda := 0
			if telatBayar == "y" || telatBayar == "Y" {
				denda = 50000 // Denda goceng
				fmt.Println("Denda Telat: Rp50.000")
			}

			total := harga + denda
			fmt.Printf("TOTAL YANG HARUS DIBAYAR: Rp%d\n", total)

			// Reset kamar jadi kosong lagi
			daftarKamar[indexDitemukan].IsIsi = false
			daftarKamar[indexDitemukan].Penghuni = "-"
			fmt.Println("✅ Check-out berhasil. Kamar kembali kosong.")
		}
	}
	tahanLayar()
}

func lihatKamarSederhana() {
	for i := 0; i < len(daftarKamar); i++ {
		status := "[KOSONG]"
		if daftarKamar[i].IsIsi {
			status = "[ISI]"
		}
		fmt.Printf("%s %s ", daftarKamar[i].Nomor, status)
	}
	fmt.Println()
}
func cekStringSama(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		charA := a[i]
		charB := b[i]
		if charA >= 'a' && charA <= 'z' {
			charA = charA - 32
		}
		if charB >= 'a' && charB <= 'z' {
			charB = charB - 32
		}

		if charA != charB {
			return false
		}
	}
	return true
}

func tampilkanMenu() {
	fmt.Println("\n=========================")
	fmt.Println("   JURAGAN KOST CLI")
	fmt.Println("=========================")
	fmt.Println("1. Cek Status Kamar")
	fmt.Println("2. Check-In (Masuk)")
	fmt.Println("3. Check-Out (Keluar)")
	fmt.Println("4. Modifikasi Harga Kamar")
	fmt.Println("5. Tambah Kamar")
	fmt.Println("6. Hapus Kamar")
	fmt.Println("7. Exit")
	fmt.Println("=========================")
}

func bersihkanLayar() {
	fmt.Print("\n\n\n\n\n\n\n\n\n\n")
}

func tahanLayar() {
	var dummy string
	fmt.Print("\nKetik apa aja terus Enter buat lanjut...")
	fmt.Scan(&dummy)
}
