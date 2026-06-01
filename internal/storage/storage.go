package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"futsal-book/internal/models"
)

func LoadOrCreate(path string) (*models.DataStore, error) {
	if _, err := os.Stat(path); err == nil {
		return load(path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	store := seededStore()
	if err := Save(path, store); err != nil {
		return nil, err
	}
	return store, nil
}

func load(path string) (*models.DataStore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var store models.DataStore
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, err
	}

	if store.NextFieldID == 0 {
		store.NextFieldID = nextIDField(store.Fields)
	}
	if store.NextRenterID == 0 {
		store.NextRenterID = nextIDRenter(store.Renters)
	}
	if store.NextBookingID == 0 {
		store.NextBookingID = nextIDBooking(store.Bookings)
	}
	return &store, nil
}

func Save(path string, store *models.DataStore) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func seededStore() *models.DataStore {
	// Mengembalikan object DataStore yang bersih/kosong tanpa data awal
	return &models.DataStore{
		Fields:        []models.Field{},
		Renters:       []models.Renter{},
		Bookings:      []models.Booking{},
		NextFieldID:   1, 
		NextRenterID:  1, 
		NextBookingID: 1,
	}
}

func nextIDField(items []models.Field) int {
	max := 0
	for _, v := range items {
		if v.ID > max {
			max = v.ID
		}
	}
	return max + 1
}

func nextIDRenter(items []models.Renter) int {
	max := 0
	for _, v := range items {
		if v.ID > max {
			max = v.ID
		}
	}
	return max + 1
}

func nextIDBooking(items []models.Booking) int {
	max := 0
	for _, v := range items {
		if v.ID > max {
			max = v.ID
		}
	}
	return max + 1
}