package service

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"futsal-book/internal/models"
)

type Service struct {
	Store *models.DataStore
}

func New(store *models.DataStore) *Service {
	return &Service{Store: store}
}

func (s *Service) AddField(name, typ string, price int, active bool) (models.Field, error) {
	name = strings.TrimSpace(name)
	typ = strings.TrimSpace(typ)
	if name == "" {
		return models.Field{}, errors.New("nama lapangan tidak boleh kosong")
	}
	if containsDigit(name) {
		return models.Field{}, errors.New("nama lapangan tidak boleh mengandung angka")
	}
	if typ == "" {
		return models.Field{}, errors.New("jenis lapangan tidak boleh kosong")
	}
	if price <= 0 {
		return models.Field{}, errors.New("harga sewa harus lebih dari 0")
	}

	field := models.Field{
		ID:           s.Store.NextFieldID,
		Name:         name,
		Type:         typ,
		PricePerHour: price,
		Active:       active,
	}
	s.Store.NextFieldID++
	s.Store.Fields = append(s.Store.Fields, field)
	return field, nil
}

func (s *Service) UpdateField(id int, name, typ string, price int, active bool) (models.Field, error) {
	idx := s.findFieldIndex(id)
	if idx == -1 {
		return models.Field{}, errors.New("lapangan tidak ditemukan")
	}
	name = strings.TrimSpace(name)
	typ = strings.TrimSpace(typ)
	if name == "" || containsDigit(name) {
		return models.Field{}, errors.New("nama lapangan harus valid dan tidak mengandung angka")
	}
	if typ == "" {
		return models.Field{}, errors.New("jenis lapangan tidak boleh kosong")
	}
	if price <= 0 {
		return models.Field{}, errors.New("harga sewa harus lebih dari 0")
	}

	s.Store.Fields[idx].Name = name
	s.Store.Fields[idx].Type = typ
	s.Store.Fields[idx].PricePerHour = price
	s.Store.Fields[idx].Active = active
	return s.Store.Fields[idx], nil
}

func (s *Service) DeleteField(id int) error {
	idx := s.findFieldIndex(id)
	if idx == -1 {
		return errors.New("lapangan tidak ditemukan")
	}
	for _, b := range s.Store.Bookings {
		if b.FieldID == id && b.Status != "cancelled" {
			return errors.New("lapangan masih memiliki booking aktif, hapus/cancel booking terlebih dahulu")
		}
	}
	s.Store.Fields = append(s.Store.Fields[:idx], s.Store.Fields[idx+1:]...)
	return nil
}

func (s *Service) ListFields() []models.Field {
	out := make([]models.Field, len(s.Store.Fields))
	copy(out, s.Store.Fields)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Service) AddRenter(name, phone string) (models.Renter, error) {
	name = strings.TrimSpace(name)
	phone = strings.TrimSpace(phone)
	if name == "" {
		return models.Renter{}, errors.New("nama penyewa tidak boleh kosong")
	}
	if containsDigit(name) {
		return models.Renter{}, errors.New("nama penyewa tidak boleh mengandung angka")
	}
	if !validPhone(phone) {
		return models.Renter{}, errors.New("nomor telepon harus berisi 10-15 digit angka")
	}
	for _, r := range s.Store.Renters {
		if r.Phone == phone {
			return models.Renter{}, errors.New("nomor telepon sudah terdaftar")
		}
	}
	renter := models.Renter{
		ID:    s.Store.NextRenterID,
		Name:  name,
		Phone: phone,
	}
	s.Store.NextRenterID++
	s.Store.Renters = append(s.Store.Renters, renter)
	return renter, nil
}

func (s *Service) UpdateRenter(id int, name, phone string) (models.Renter, error) {
	idx := s.findRenterIndex(id)
	if idx == -1 {
		return models.Renter{}, errors.New("penyewa tidak ditemukan")
	}
	name = strings.TrimSpace(name)
	phone = strings.TrimSpace(phone)
	if name == "" || containsDigit(name) {
		return models.Renter{}, errors.New("nama penyewa harus valid dan tidak mengandung angka")
	}
	if !validPhone(phone) {
		return models.Renter{}, errors.New("nomor telepon harus berisi 10-15 digit angka")
	}
	for _, r := range s.Store.Renters {
		if r.Phone == phone && r.ID != id {
			return models.Renter{}, errors.New("nomor telepon sudah dipakai penyewa lain")
		}
	}
	s.Store.Renters[idx].Name = name
	s.Store.Renters[idx].Phone = phone
	return s.Store.Renters[idx], nil
}

func (s *Service) DeleteRenter(id int) error {
	idx := s.findRenterIndex(id)
	if idx == -1 {
		return errors.New("penyewa tidak ditemukan")
	}
	for _, b := range s.Store.Bookings {
		if b.RenterID == id && b.Status != "cancelled" {
			return errors.New("penyewa masih punya booking aktif, cancel booking terlebih dahulu")
		}
	}
	s.Store.Renters = append(s.Store.Renters[:idx], s.Store.Renters[idx+1:]...)
	return nil
}

func (s *Service) ListRenters() []models.Renter {
	out := make([]models.Renter, len(s.Store.Renters))
	copy(out, s.Store.Renters)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Service) CreateBooking(fieldID, renterID int, date string, startHour, duration int) (models.Booking, error) {
	if duration <= 0 {
		return models.Booking{}, errors.New("durasi harus lebih dari 0")
	}
	if !isValidHour(startHour) {
		return models.Booking{}, errors.New("jam mulai harus di antara 08 sampai 21")
	}
	if startHour+duration > 22 {
		return models.Booking{}, errors.New("booking melewati jam operasional (maksimal selesai jam 22)")
	}
	if _, err := parseDate(date); err != nil {
		return models.Booking{}, errors.New("format tanggal harus YYYY-MM-DD")
	}

	field, ok := s.findFieldByID(fieldID)
	if !ok {
		return models.Booking{}, errors.New("lapangan tidak ditemukan")
	}
	if !field.Active {
		return models.Booking{}, errors.New("lapangan sedang nonaktif")
	}
	if _, ok := s.findRenterByID(renterID); !ok {
		return models.Booking{}, errors.New("penyewa tidak ditemukan")
	}
	if !s.isSlotAvailable(fieldID, date, startHour, duration, 0) {
		return models.Booking{}, errors.New("slot waktu tidak tersedia")
	}

	total := field.PricePerHour * duration
	booking := models.Booking{
		ID:         s.Store.NextBookingID,
		FieldID:    fieldID,
		RenterID:   renterID,
		Date:       date,
		StartHour:  startHour,
		Duration:   duration,
		TotalPrice: total,
		Status:     "booked",
		CreatedAt:  currentTimestamp(),
	}
	s.Store.NextBookingID++
	s.Store.Bookings = append(s.Store.Bookings, booking)
	return booking, nil
}

func (s *Service) UpdateBookingStatus(id int, status string) (models.Booking, error) {
	idx := s.findBookingIndex(id)
	if idx == -1 {
		return models.Booking{}, errors.New("booking tidak ditemukan")
	}
	status = strings.ToLower(strings.TrimSpace(status))
	if status != "booked" && status != "completed" && status != "cancelled" {
		return models.Booking{}, errors.New("status hanya boleh booked, completed, atau cancelled")
	}
	s.Store.Bookings[idx].Status = status
	return s.Store.Bookings[idx], nil
}

func (s *Service) ListBookings() []models.Booking {
	out := make([]models.Booking, len(s.Store.Bookings))
	copy(out, s.Store.Bookings)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Service) findFieldIndex(id int) int {
	for i, v := range s.Store.Fields {
		if v.ID == id {
			return i
		}
	}
	return -1
}

func (s *Service) findRenterIndex(id int) int {
	for i, v := range s.Store.Renters {
		if v.ID == id {
			return i
		}
	}
	return -1
}

func (s *Service) findBookingIndex(id int) int {
	for i, v := range s.Store.Bookings {
		if v.ID == id {
			return i
		}
	}
	return -1
}

func (s *Service) findFieldByID(id int) (models.Field, bool) {
	for _, v := range s.Store.Fields {
		if v.ID == id {
			return v, true
		}
	}
	return models.Field{}, false
}

func (s *Service) findRenterByID(id int) (models.Renter, bool) {
	for _, v := range s.Store.Renters {
		if v.ID == id {
			return v, true
		}
	}
	return models.Renter{}, false
}

func (s *Service) activeBookingsFor(fieldID int, date string) []models.Booking {
	res := []models.Booking{}
	for _, b := range s.Store.Bookings {
		if b.FieldID == fieldID && b.Date == date && b.Status != "cancelled" {
			res = append(res, b)
		}
	}
	return res
}

func (s *Service) isSlotAvailable(fieldID int, date string, startHour, duration int, ignoreBookingID int) bool {
	endHour := startHour + duration
	for _, b := range s.Store.Bookings {
		if b.Status == "cancelled" || b.FieldID != fieldID || b.Date != date || b.ID == ignoreBookingID {
			continue
		}
		bStart := b.StartHour
		bEnd := b.StartHour + b.Duration
		if startHour < bEnd && endHour > bStart {
			return false
		}
	}
	return true
}

func (s *Service) AvailableSlots(date string) ([]models.AvailableSlot, error) {
	if _, err := parseDate(date); err != nil {
		return nil, errors.New("format tanggal harus YYYY-MM-DD")
	}
	var slots []models.AvailableSlot
	for _, field := range s.Store.Fields {
		if !field.Active {
			continue
		}
		for hour := 8; hour <= 21; hour++ {
			if s.isSlotAvailable(field.ID, date, hour, 1, 0) {
				slots = append(slots, models.AvailableSlot{
					FieldID:   field.ID,
					FieldName: field.Name,
					Date:      date,
					StartHour: hour,
					EndHour:   hour + 1,
					Price:     field.PricePerHour,
					Status:    "Tersedia",
				})
			}
		}
	}
	return slots, nil
}

func (s *Service) SearchRenterSequentialByName(query string) []models.Renter {
	q := normalize(query)
	res := []models.Renter{}
	for _, r := range s.Store.Renters {
		if strings.Contains(normalize(r.Name), q) {
			res = append(res, r)
		}
	}
	return res
}

func (s *Service) SearchRenterSequentialByPhone(query string) []models.Renter {
	q := strings.TrimSpace(query)
	res := []models.Renter{}
	for _, r := range s.Store.Renters {
		if strings.Contains(r.Phone, q) {
			res = append(res, r)
		}
	}
	return res
}

func (s *Service) SearchRenterBinaryByName(query string) *models.Renter {
	q := normalize(query)
	items := make([]models.Renter, len(s.Store.Renters))
	copy(items, s.Store.Renters)
	sort.Slice(items, func(i, j int) bool {
		return normalize(items[i].Name) < normalize(items[j].Name)
	})
	lo, hi := 0, len(items)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		m := normalize(items[mid].Name)
		if m == q {
			return &items[mid]
		}
		if m < q {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return nil
}

func (s *Service) SearchRenterBinaryByPhone(query string) *models.Renter {
	q := strings.TrimSpace(query)
	items := make([]models.Renter, len(s.Store.Renters))
	copy(items, s.Store.Renters)
	sort.Slice(items, func(i, j int) bool { return items[i].Phone < items[j].Phone })
	lo, hi := 0, len(items)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		m := items[mid].Phone
		if m == q {
			return &items[mid]
		}
		if m < q {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return nil
}

func SelectionSortSlotsByStartHour(items []models.AvailableSlot) {
	for i := 0; i < len(items)-1; i++ {
		minIdx := i
		for j := i + 1; j < len(items); j++ {
			if items[j].StartHour < items[minIdx].StartHour || (items[j].StartHour == items[minIdx].StartHour && items[j].FieldName < items[minIdx].FieldName) {
				minIdx = j
			}
		}
		items[i], items[minIdx] = items[minIdx], items[i]
	}
}

func InsertionSortSlotsByPrice(items []models.AvailableSlot) {
	for i := 1; i < len(items); i++ {
		key := items[i]
		j := i - 1
		for j >= 0 && (items[j].Price > key.Price || (items[j].Price == key.Price && items[j].StartHour > key.StartHour)) {
			items[j+1] = items[j]
			j--
		}
		items[j+1] = key
	}
}

func (s *Service) MonthlyRevenue(month string) (int, int) {
	total := 0
	count := 0
	for _, b := range s.Store.Bookings {
		if b.Status == "cancelled" {
			continue
		}
		key, err := monthKey(b.Date)
		if err != nil {
			continue
		}
		if key == month {
			total += b.TotalPrice
			count++
		}
	}
	return total, count
}

func (s *Service) MostBookedHour(month string) (int, int, error) {
	counts := map[int]int{}
	for _, b := range s.Store.Bookings {
		if b.Status == "cancelled" {
			continue
		}
		key, err := monthKey(b.Date)
		if err != nil {
			continue
		}
		if key == month {
			for _, hour := range inclusiveHours(b.StartHour, b.Duration) {
				counts[hour]++
			}
		}
	}
	if len(counts) == 0 {
		return 0, 0, errors.New("belum ada booking pada bulan tersebut")
	}
	bestHour, bestCount := 0, 0
	for hour, cnt := range counts {
		if cnt > bestCount || (cnt == bestCount && hour < bestHour) {
			bestHour = hour
			bestCount = cnt
		}
	}
	return bestHour, bestCount, nil
}

func (s *Service) Summary() string {
	return fmt.Sprintf("Lapangan: %d | Penyewa: %d | Booking: %d", len(s.Store.Fields), len(s.Store.Renters), len(s.Store.Bookings))
}
