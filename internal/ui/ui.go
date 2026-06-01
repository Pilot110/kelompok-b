package ui

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"futsal-book/internal/models"
)

var reader = bufio.NewReader(os.Stdin)

func ReadLine(prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func ReadInt(prompt string) (int, error) {
	text := ReadLine(prompt)
	return strconv.Atoi(strings.TrimSpace(text))
}

func ReadBool(prompt string, defaultYes bool) bool {
	def := "y"
	if !defaultYes {
		def = "n"
	}
	text := strings.ToLower(ReadLine(fmt.Sprintf("%s [y/n] (default %s): ", prompt, def)))
	if text == "" {
		return defaultYes
	}
	return text == "y" || text == "yes" || text == "ya"
}

func Pause() {
	fmt.Println("\nTekan ENTER untuk lanjut...")
	_, _ = reader.ReadString('\n')
}

func Divider() {
	fmt.Println(strings.Repeat("-", 90))
}

func PrintHeader(title string) {
	Divider()
	fmt.Println(title)
	Divider()
}

func PrintFields(items []models.Field) {
	if len(items) == 0 {
		fmt.Println("Data lapangan masih kosong.")
		return
	}
	fmt.Printf("%-5s %-18s %-20s %-15s %-8s\n", "ID", "Nama", "Jenis", "Harga/Jam", "Aktif")
	for _, v := range items {
		status := "Tidak"
		if v.Active {
			status = "Ya"
		}
		fmt.Printf("%-5d %-18s %-20s %-15s %-8s\n", v.ID, v.Name, v.Type, rupiah(v.PricePerHour), status)
	}
}

func PrintRenters(items []models.Renter) {
	if len(items) == 0 {
		fmt.Println("Data penyewa masih kosong.")
		return
	}
	fmt.Printf("%-5s %-20s %-15s\n", "ID", "Nama", "Telepon")
	for _, v := range items {
		fmt.Printf("%-5d %-20s %-15s\n", v.ID, v.Name, v.Phone)
	}
}

func PrintBookings(items []models.Booking, fieldNameByID, renterNameByID func(int) string) {
	if len(items) == 0 {
		fmt.Println("Data booking masih kosong.")
		return
	}
	fmt.Printf("%-5s %-14s %-15s %-12s %-8s %-8s %-14s %-12s\n", "ID", "Lapangan", "Penyewa", "Tanggal", "Jam", "Durasi", "Total", "Status")
	for _, v := range items {
		fmt.Printf("%-5d %-14s %-15s %-12s %-8d %-8d %-14s %-12s\n",
			v.ID, fieldNameByID(v.FieldID), renterNameByID(v.RenterID), v.Date, v.StartHour, v.Duration, rupiah(v.TotalPrice), v.Status)
	}
}

func PrintSlots(items []models.AvailableSlot) {
	if len(items) == 0 {
		fmt.Println("Tidak ada jadwal kosong untuk tanggal tersebut.")
		return
	}
	fmt.Printf("%-5s %-14s %-12s %-10s %-10s %-14s %-12s\n", "ID", "Lapangan", "Tanggal", "Mulai", "Selesai", "Harga/Jam", "Status")
	for i, v := range items {
		fmt.Printf("%-5d %-14s %-12s %-10s %-10s %-14s %-12s\n", i+1, v.FieldName, v.Date, fmt.Sprintf("%02d:00", v.StartHour), fmt.Sprintf("%02d:00", v.EndHour), rupiah(v.Price), v.Status)
	}
}

func PrintMessage(msg string) {
	fmt.Println(msg)
}

func rupiah(n int) string {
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
	parts = append([]string{strconv.Itoa(n)}, parts...)
	res := strings.Join(parts, ".")
	if neg {
		res = "-" + res
	}
	return "Rp" + res
}
