package main

import (
	"fmt"
	"os"
	"strings"

	"futsal-book/internal/models"
	"futsal-book/internal/service"
	"futsal-book/internal/storage"
	"futsal-book/internal/ui"
)

const storePath = "data/store.json"

func main() {
	store, err := storage.LoadOrCreate(storePath)
	if err != nil {
		fmt.Println("Gagal memuat data:", err)
		os.Exit(1)
	}

	svc := service.New(store)

	for {
		ui.PrintHeader("Futsal-Book | Backend CLI")
		fmt.Println("1. Kelola Lapangan")
		fmt.Println("2. Kelola Penyewa")
		fmt.Println("3. Booking Lapangan")
		fmt.Println("4. Pencarian Penyewa")
		fmt.Println("5. Sorting Jadwal Kosong")
		fmt.Println("6. Statistik")
		fmt.Println("0. Keluar")

		choice := ui.ReadLine("Pilih menu: ")
		switch choice {
		case "1":
			fieldMenu(svc)
			mustSave(svc)
		case "2":
			renterMenu(svc)
			mustSave(svc)
		case "3":
			bookingMenu(svc)
			mustSave(svc)
		case "4":
			searchMenu(svc)
		case "5":
			sortMenu(svc)
		case "6":
			statsMenu(svc)
		case "0":
			mustSave(svc)
			fmt.Println("Terima kasih sudah menggunakan Futsal-Book.")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func mustSave(svc *service.Service) {
	if err := storage.Save(storePath, svc.Store); err != nil {
		fmt.Println("[PERINGATAN] Gagal menyimpan data:", err)
	}
}

func fieldMenu(svc *service.Service) {
	for {
		ui.PrintHeader("Kelola Lapangan")
		fmt.Println("1. Lihat semua lapangan")
		fmt.Println("2. Tambah lapangan")
		fmt.Println("3. Ubah lapangan")
		fmt.Println("4. Hapus lapangan")
		fmt.Println("0. Kembali")
		choice := ui.ReadLine("Pilih menu: ")
		switch choice {
		case "1":
			ui.PrintFields(svc.ListFields())
			ui.Pause()
		case "2":
			name := ui.ReadLine("Nama lapangan: ")
			typ := ui.ReadLine("Jenis lapangan: ")
			price, err := ui.ReadInt("Harga per jam: ")
			if err != nil {
				fmt.Println("Input harga tidak valid.")
				ui.Pause()
				continue
			}
			active := ui.ReadBool("Aktifkan lapangan?", true)
			field, err := svc.AddField(name, typ, price, active)
			if err != nil {
				fmt.Println("Gagal menambah lapangan:", err)
			} else {
				fmt.Printf("Lapangan berhasil ditambahkan: ID %d\n", field.ID)
			}
			ui.Pause()
		case "3":
			id, err := ui.ReadInt("ID lapangan yang diubah: ")
			if err != nil {
				fmt.Println("ID tidak valid.")
				ui.Pause()
				continue
			}
			name := ui.ReadLine("Nama baru: ")
			typ := ui.ReadLine("Jenis baru: ")
			price, err := ui.ReadInt("Harga baru per jam: ")
			if err != nil {
				fmt.Println("Input harga tidak valid.")
				ui.Pause()
				continue
			}
			active := ui.ReadBool("Aktifkan lapangan?", true)
			field, err := svc.UpdateField(id, name, typ, price, active)
			if err != nil {
				fmt.Println("Gagal mengubah lapangan:", err)
			} else {
				fmt.Printf("Lapangan berhasil diubah: %+v\n", field)
			}
			ui.Pause()
		case "4":
			id, err := ui.ReadInt("ID lapangan yang dihapus: ")
			if err != nil {
				fmt.Println("ID tidak valid.")
				ui.Pause()
				continue
			}
			if err := svc.DeleteField(id); err != nil {
				fmt.Println("Gagal menghapus lapangan:", err)
			} else {
				fmt.Println("Lapangan berhasil dihapus.")
			}
			ui.Pause()
		case "0":
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func renterMenu(svc *service.Service) {
	for {
		ui.PrintHeader("Kelola Penyewa")
		fmt.Println("1. Lihat semua penyewa")
		fmt.Println("2. Tambah penyewa")
		fmt.Println("3. Ubah penyewa")
		fmt.Println("4. Hapus penyewa")
		fmt.Println("0. Kembali")
		choice := ui.ReadLine("Pilih menu: ")
		switch choice {
		case "1":
			ui.PrintRenters(svc.ListRenters())
			ui.Pause()
		case "2":
			name := ui.ReadLine("Nama penyewa: ")
			phone := ui.ReadLine("Nomor telepon: ")
			renter, err := svc.AddRenter(name, phone)
			if err != nil {
				fmt.Println("Gagal menambah penyewa:", err)
			} else {
				fmt.Printf("Penyewa berhasil ditambahkan: ID %d\n", renter.ID)
			}
			ui.Pause()
		case "3":
			id, err := ui.ReadInt("ID penyewa yang diubah: ")
			if err != nil {
				fmt.Println("ID tidak valid.")
				ui.Pause()
				continue
			}
			name := ui.ReadLine("Nama baru: ")
			phone := ui.ReadLine("Nomor telepon baru: ")
			renter, err := svc.UpdateRenter(id, name, phone)
			if err != nil {
				fmt.Println("Gagal mengubah penyewa:", err)
			} else {
				fmt.Printf("Penyewa berhasil diubah: %+v\n", renter)
			}
			ui.Pause()
		case "4":
			id, err := ui.ReadInt("ID penyewa yang dihapus: ")
			if err != nil {
				fmt.Println("ID tidak valid.")
				ui.Pause()
				continue
			}
			if err := svc.DeleteRenter(id); err != nil {
				fmt.Println("Gagal menghapus penyewa:", err)
			} else {
				fmt.Println("Penyewa berhasil dihapus.")
			}
			ui.Pause()
		case "0":
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func bookingMenu(svc *service.Service) {
	for {
		ui.PrintHeader("Booking Lapangan")
		fmt.Println("1. Buat booking")
		fmt.Println("2. Lihat semua booking")
		fmt.Println("3. Ubah status booking")
		fmt.Println("4. Lihat slot kosong")
		fmt.Println("0. Kembali")
		choice := ui.ReadLine("Pilih menu: ")
		switch choice {
		case "1":
			ui.PrintFields(svc.ListFields())
			ui.PrintRenters(svc.ListRenters())
			fieldID, err := ui.ReadInt("ID lapangan: ")
			if err != nil {
				fmt.Println("ID lapangan tidak valid.")
				ui.Pause()
				continue
			}
			renterID, err := ui.ReadInt("ID penyewa: ")
			if err != nil {
				fmt.Println("ID penyewa tidak valid.")
				ui.Pause()
				continue
			}
			date := ui.ReadLine("Tanggal (YYYY-MM-DD): ")
			startHour, err := ui.ReadInt("Jam mulai (08-21): ")
			if err != nil {
				fmt.Println("Jam tidak valid.")
				ui.Pause()
				continue
			}
			duration, err := ui.ReadInt("Durasi (jam): ")
			if err != nil {
				fmt.Println("Durasi tidak valid.")
				ui.Pause()
				continue
			}
			booking, err := svc.CreateBooking(fieldID, renterID, date, startHour, duration)
			if err != nil {
				fmt.Println("Gagal membuat booking:", err)
			} else {
				fmt.Printf("Booking berhasil dibuat. ID: %d | Total: %s\n", booking.ID, formatRupiah(booking.TotalPrice))
			}
			ui.Pause()
		case "2":
			ui.PrintBookings(svc.ListBookings(), func(id int) string { return fieldNameByID(svc.Store.Fields, id) }, func(id int) string { return renterNameByID(svc.Store.Renters, id) })
			ui.Pause()
		case "3":
			id, err := ui.ReadInt("ID booking: ")
			if err != nil {
				fmt.Println("ID tidak valid.")
				ui.Pause()
				continue
			}
			status := ui.ReadLine("Status baru (booked/completed/cancelled): ")
			booking, err := svc.UpdateBookingStatus(id, status)
			if err != nil {
				fmt.Println("Gagal mengubah status:", err)
			} else {
				fmt.Printf("Status booking #%d berhasil diubah menjadi %s\n", booking.ID, booking.Status)
			}
			ui.Pause()
		case "4":
			date := ui.ReadLine("Tanggal untuk melihat slot kosong (YYYY-MM-DD): ")
			slots, err := svc.AvailableSlots(date)
			if err != nil {
				fmt.Println("Gagal mengambil slot kosong:", err)
			} else {
				ui.PrintSlots(slots)
			}
			ui.Pause()
		case "0":
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func searchMenu(svc *service.Service) {
	ui.PrintHeader("Pencarian Penyewa")
	fmt.Println("1. Sequential Search by Nama")
	fmt.Println("2. Sequential Search by Nomor Telepon")
	fmt.Println("3. Binary Search by Nama")
	fmt.Println("4. Binary Search by Nomor Telepon")
	choice := ui.ReadLine("Pilih menu: ")
	query := ui.ReadLine("Masukkan kata kunci: ")

	switch choice {
	case "1":
		res := svc.SearchRenterSequentialByName(query)
		ui.PrintRenters(res)
	case "2":
		res := svc.SearchRenterSequentialByPhone(query)
		ui.PrintRenters(res)
	case "3":
		res := svc.SearchRenterBinaryByName(query)
		if res == nil {
			fmt.Println("Data tidak ditemukan.")
		} else {
			ui.PrintRenters([]models.Renter{*res})
		}
	case "4":
		res := svc.SearchRenterBinaryByPhone(query)
		if res == nil {
			fmt.Println("Data tidak ditemukan.")
		} else {
			ui.PrintRenters([]models.Renter{*res})
		}
	default:
		fmt.Println("Pilihan tidak valid.")
	}
	ui.Pause()
}

func sortMenu(svc *service.Service) {
	ui.PrintHeader("Sorting Jadwal Kosong")
	date := ui.ReadLine("Tanggal slot kosong (YYYY-MM-DD): ")
	slots, err := svc.AvailableSlots(date)
	if err != nil {
		fmt.Println("Gagal mengambil slot kosong:", err)
		ui.Pause()
		return
	}
	fmt.Println("1. Selection Sort berdasarkan jam mulai")
	fmt.Println("2. Insertion Sort berdasarkan harga")
	choice := ui.ReadLine("Pilih metode sorting: ")

	switch choice {
	case "1":
		service.SelectionSortSlotsByStartHour(slots)
		ui.PrintSlots(slots)
	case "2":
		service.InsertionSortSlotsByPrice(slots)
		ui.PrintSlots(slots)
	default:
		fmt.Println("Pilihan tidak valid.")
	}
	ui.Pause()
}

func statsMenu(svc *service.Service) {
	ui.PrintHeader("Statistik")
	month := ui.ReadLine("Masukkan bulan (YYYY-MM): ")
	total, count := svc.MonthlyRevenue(month)
	fmt.Printf("Total transaksi pada %s: %d\n", month, count)
	fmt.Printf("Total pendapatan bulanan: %s\n", formatRupiah(total))

	hour, freq, err := svc.MostBookedHour(month)
	if err != nil {
		fmt.Println("Jam paling sering dipesan: belum ada data")
	} else {
		fmt.Printf("Jam paling sering dipesan: %02d:00 dengan %d kali pemesanan\n", hour, freq)
	}
	ui.Pause()
}

func fieldNameByID(items []models.Field, id int) string {
	for _, v := range items {
		if v.ID == id {
			return v.Name
		}
	}
	return fmt.Sprintf("Lapangan#%d", id)
}

func renterNameByID(items []models.Renter, id int) string {
	for _, v := range items {
		if v.ID == id {
			return v.Name
		}
	}
	return fmt.Sprintf("Penyewa#%d", id)
}

func formatRupiah(n int) string {
	if n == 0 {
		return "Rp0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	parts := []string{}
	for n >= 1000 {
		parts = append([]string{fmt.Sprintf("%03d", n%1000)}, parts...)
		n /= 1000
	}
	parts = append([]string{fmt.Sprintf("%d", n)}, parts...)
	res := strings.Join(parts, ".")
	if neg {
		res = "-" + res
	}
	return "Rp" + res
}
