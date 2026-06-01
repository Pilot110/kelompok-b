# Futsal-Book (Backend CLI) — Tugas Besar Algoritma Pemrograman 2

Aplikasi **Futsal-Book** adalah program backend berbasis **Go** tanpa frontend yang digunakan untuk mengelola:

- data lapangan futsal,
- data penyewa,
- booking / transaksi penyewaan,
- pencarian data penyewa,
- sorting jadwal kosong,
- statistik pendapatan bulanan.

Project ini dibuat sebagai **CLI (Command Line Interface)** agar sesuai dengan fokus mata kuliah algoritma dan pemrograman.

---

## 1) Struktur Folder

```text
futsal-book/
├── go.mod
├── main.go
├── README.md
├── data/
│   ├── .gitkeep
│   └── store.json          # dibuat otomatis saat program dijalankan
└── internal/
    ├── models/
    │   └── models.go
    ├── service/
    │   ├── helpers.go
    │   ├── service.go
    │   └── ...
    ├── storage/
    │   └── storage.go
    └── ui/
        └── ui.go
```

---

## 2) Fitur yang Sudah Disesuaikan dengan Instruksi Tugas

### a. CRUD data lapangan dan penyewa
- tambah data
- ubah data
- hapus data
- lihat data

### b. Transaksi penyewaan dan status ketersediaan
- booking lapangan
- cek jam operasional
- cek konflik jadwal otomatis
- ubah status booking: `booked`, `completed`, `cancelled`

### c. Pencarian penyewa menggunakan Sequential Search dan Binary Search
- pencarian berdasarkan **nama**
- pencarian berdasarkan **nomor telepon**
- Sequential Search: cocok untuk data acak / partial match
- Binary Search: pencarian exact match pada data yang sudah diurutkan sementara di dalam program

### d. Sorting jadwal kosong menggunakan Selection Sort dan Insertion Sort
- **Selection Sort** untuk mengurutkan slot kosong berdasarkan **jam mulai**
- **Insertion Sort** untuk mengurutkan slot kosong berdasarkan **harga sewa**

### e. Statistik
- total pendapatan bulanan
- jumlah transaksi pada bulan tertentu
- jam yang paling sering dipesan pelanggan

---

## 3) Aturan Data yang Dipakai

### Lapangan
Field yang disimpan:
- ID
- nama lapangan
- jenis lapangan
- harga per jam
- status aktif / tidak aktif

### Penyewa
Field yang disimpan:
- ID
- nama penyewa
- nomor telepon

### Booking
Field yang disimpan:
- ID booking
- ID lapangan
- ID penyewa
- tanggal booking
- jam mulai
- durasi
- total harga
- status booking
- waktu dibuat

---

## 4) Asumsi Operasional

Program ini memakai jam operasional:
- mulai: **08:00**
- selesai: **22:00**

Artinya:
- booking boleh dimulai dari jam 08 sampai 21
- booking tidak boleh melewati jam 22

Contoh:
- start jam 20, durasi 2 jam → valid
- start jam 21, durasi 2 jam → tidak valid karena selesai jam 23

---

## 5) Cara Menjalankan Program

### Syarat
- Install **Go 1.22+**

### Jalankan dari terminal
Masuk ke folder project:

```bash
cd futsal-book
```

Lalu jalankan:

```bash
go run .
```

Kalau ingin build menjadi file executable:

```bash
go build -o futsal-book
```

Lalu jalankan:

```bash
./futsal-book
```

Di Windows:

```bash
futsal-book.exe
```

---

## 6) Alur Penggunaan

### Menu utama
- Kelola Lapangan
- Kelola Penyewa
- Booking Lapangan
- Pencarian Penyewa
- Sorting Jadwal Kosong
- Statistik
- Keluar

### Contoh alur kerja
1. Tambah data lapangan
2. Tambah data penyewa
3. Buat booking
4. Cek slot kosong
5. Cari data penyewa
6. Lihat statistik bulanan

---

## 7) Penjelasan Singkat Algoritma yang Dipakai

### Sequential Search
Program mengecek data satu per satu dari awal sampai akhir.
Cocok untuk:
- pencarian nama
- pencarian nomor telepon
- data yang belum tentu terurut

### Binary Search
Data diurutkan dulu sementara di memori, lalu pencarian dilakukan dengan membagi area pencarian menjadi dua.
Cocok untuk:
- nama exact match
- nomor telepon exact match

### Selection Sort
Program mencari elemen terkecil dari sisa data, lalu menukar posisinya.
Dipakai untuk:
- mengurutkan slot kosong berdasarkan jam mulai

### Insertion Sort
Program menyisipkan elemen ke posisi yang tepat di bagian data yang sudah terurut.
Dipakai untuk:
- mengurutkan slot kosong berdasarkan harga sewa

---

## 8) File Penyimpanan Data

Data disimpan otomatis ke:

```text
data/store.json
```

Artinya data tidak hilang setelah program ditutup.

Jika ingin reset data, cukup hapus file:

```text
data/store.json
```

Lalu jalankan ulang program.

---

## 9) Data Awal

Project ini sudah disiapkan dengan data awal agar langsung bisa dicoba:
- beberapa lapangan
- beberapa penyewa
- beberapa booking contoh

Ini membantu saat demo ke dosen karena menu tidak kosong.

---

## 10) Catatan Penting untuk Presentasi

Saat presentasi, tekankan poin berikut:
- backend tanpa frontend memang sengaja dibuat agar fokus pada algoritma
- search dan sort dibuat manual, bukan memakai library instan
- booking dicek terhadap konflik jadwal
- data tersimpan ke file JSON supaya program lebih realistis
- program sudah memuat CRUD, search, sort, dan statistik sesuai instruksi

---

## 11) Ide Pengembangan Lanjutan

Kalau dosen meminta fitur tambahan, project ini masih mudah dikembangkan menjadi:
- API REST
- database MySQL
- login admin
- laporan PDF/Excel
- dashboard web

Namun untuk tugas besar ini, versi CLI backend sudah sangat layak.

---

## 12) Ringkasan Singkat

Project ini sudah mencakup:
- CRUD lapangan dan penyewa
- booking lapangan
- cek slot kosong
- sequential search
- binary search
- selection sort
- insertion sort
- statistik bulanan
- penyimpanan data otomatis

