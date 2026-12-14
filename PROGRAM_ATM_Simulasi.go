package main

import "fmt"

func main() {
	var PIN, PIN_BENAR, Transaksi, Rek_Tujuan, Ulangi string
	var Saldo, Jumlah_Tarik, Setoran, Jumlah_Transfer float64
	var Percobaan, i int
	var PIN_Valid, Rek_Valid, Login_Berhasil bool

	Saldo = 1000000
	PIN_BENAR = "123456"
	Percobaan = 0
	Login_Berhasil = false

	fmt.Println("Masukkan kartu ATM.")

	// Perulangan maksimal 3 kali percobaan PIN
	for Percobaan < 3 && !Login_Berhasil {
		fmt.Print("Masukkan PIN (6 digit angka): ")
		fmt.Scan(&PIN)

		// Validasi PIN manual tanpa library strconv/strings
		PIN_Valid = true
		if len(PIN) != 6 {
			PIN_Valid = false
		} else {
			for i = 0; i < 6; i++ {
				if PIN[i] < '0' || PIN[i] > '9' {
					PIN_Valid = false
				}
			}
		}

		if !PIN_Valid {
			Percobaan++
			fmt.Printf("PIN tidak valid. PIN harus terdiri dari 6 angka. (Sisa percobaan: %d)\n", 3-Percobaan)
		} else {
			if PIN == PIN_BENAR {
				Login_Berhasil = true
				fmt.Println("PIN sesuai. Selamat datang!")
			} else {
				Percobaan++
				fmt.Printf("Maaf, PIN Anda salah. (Sisa percobaan: %d)\n", 3-Percobaan)
			}
		}
	}

	// Cek apakah login berhasil atau terblokir
	if !Login_Berhasil {
		fmt.Println("Anda telah salah memasukkan PIN 3 kali. Kartu ATM Anda terblokir.")
	} else {
		Ulangi = "y"
		// Perulangan menu transaksi selama user memilih y/Y
		for Ulangi == "y" || Ulangi == "Y" {
			fmt.Println("\n=== MENU TRANSAKSI ATM ===")
			fmt.Println("1. Penarikan")
			fmt.Println("2. Penyetoran")
			fmt.Println("3. Transfer Simulasi")
			fmt.Println("4. Cek Saldo")
			fmt.Print("Pilih metode transaksi (1-4): ")
			fmt.Scan(&Transaksi)

			if Transaksi == "1" {
				// 1. Transaksi Penarikan
				fmt.Print("Masukkan jumlah saldo yang ingin ditarik: ")
				fmt.Scan(&Jumlah_Tarik)

				if Jumlah_Tarik <= 0 {
					fmt.Println("Jumlah penarikan tidak valid.")
				} else if Jumlah_Tarik > Saldo {
					fmt.Println("Saldo tidak mencukupi.")
				} else {
					Saldo = Saldo - Jumlah_Tarik
					fmt.Println("Penarikan berhasil.")
					fmt.Printf("Sisa saldo Anda: Rp%.2f\n", Saldo)
				}

			} else if Transaksi == "2" {
				// 2. Transaksi Penyetoran
				fmt.Print("Masukkan jumlah saldo yang ingin disetor: ")
				fmt.Scan(&Setoran)

				if Setoran <= 0 {
					fmt.Println("Jumlah setoran tidak valid.")
				} else {
					Saldo = Saldo + Setoran
					fmt.Println("Penyetoran berhasil.")
					fmt.Printf("Saldo Anda saat ini: Rp%.2f\n", Saldo)
				}

			} else if Transaksi == "3" {
				// 3. Transaksi Transfer Simulasi
				fmt.Print("Masukkan nomor rekening tujuan (minimal 8 digit): ")
				fmt.Scan(&Rek_Tujuan)

				// Validasi nomor rekening tujuan manual
				Rek_Valid = true
				if len(Rek_Tujuan) < 8 {
					Rek_Valid = false
				} else {
					for i = 0; i < len(Rek_Tujuan); i++ {
						if Rek_Tujuan[i] < '0' || Rek_Tujuan[i] > '9' {
							Rek_Valid = false
						}
					}
				}

				if !Rek_Valid {
					fmt.Println("Nomor rekening tujuan tidak valid (harus angka minimal 8 digit).")
				} else {
					fmt.Print("Masukkan nominal transfer: ")
					fmt.Scan(&Jumlah_Transfer)

					if Jumlah_Transfer <= 0 {
						fmt.Println("Nominal transfer tidak valid.")
					} else if Jumlah_Transfer > Saldo {
						fmt.Println("Saldo tidak mencukupi untuk melakukan transfer.")
					} else {
						Saldo = Saldo - Jumlah_Transfer
						fmt.Println("Transfer berhasil!")
						fmt.Printf("Rekening Tujuan : %s\n", Rek_Tujuan)
						fmt.Printf("Nominal Transfer: Rp%.2f\n", Jumlah_Transfer)
						fmt.Printf("Sisa Saldo      : Rp%.2f\n", Saldo)
					}
				}

			} else if Transaksi == "4" {
				// 4. Cek Saldo
				fmt.Printf("Saldo Anda saat ini: Rp%.2f\n", Saldo)

			} else {
				fmt.Println("Pilihan transaksi tidak valid.")
			}

			fmt.Print("\nApakah Anda ingin melakukan transaksi lagi? (y/n): ")
			fmt.Scan(&Ulangi)
		}
	}

	fmt.Println("Terima kasih telah menggunakan ATM.")
}