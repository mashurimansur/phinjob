# phinjob

**phinjob** adalah utilitas otomatisasi untuk menjalankan serangkaian tes load/performance menggunakan Apache JMeter, dengan notifikasi real-time ke Telegram dan Discord. Program ini mendukung eksekusi task secara serial maupun paralel, logging, serta pembuatan dan analisis report otomatis.

## Fitur

- Menjalankan beberapa file JMeter (`.jmx`) secara serial atau paralel.
- Mengirim notifikasi ke Telegram dan Discord saat task dimulai, selesai, dan saat report selesai dibuat.
- Otomatis menghapus file CSV lama sebelum menjalankan task baru.
- Membuat report HTML dari hasil JMeter.
- Analisis otomatis hasil CSV: menghitung TPS, rata-rata response time, error rate, dsb.
- Logging ke file dan terminal.
- Mode daemon/background.
- Melihat log eksekusi.

## Kebutuhan Sistem

- **Go** 1.20+
- **Apache JMeter** (dengan path: `/opt/jmeter/bin/jmeter.sh`)
- Koneksi internet (untuk notifikasi Telegram & Discord)
- File task (daftar nama file JMeter tanpa ekstensi)
- File JMeter (`.jmx`) sesuai nama task

## Instalasi

1. **Clone repo & install dependencies:**
   ```bash
   git clone <repo-url>
   cd phinjob
   go mod tidy
   ```

2. **Pastikan JMeter terinstall dan dapat diakses di `/opt/jmeter/bin/jmeter.sh`.**

3. **(Opsional) Edit token Telegram, chat ID, dan Discord webhook di `main.go` jika ingin menggunakan channel lain.**

## Cara Penggunaan

### 1. Siapkan file daftar task

Buat file teks (misal: `test.txt`) berisi daftar nama file JMeter (tanpa ekstensi):

```
test
test2
```

### 2. Jalankan program

#### Serial (default):

```bash
go run main.go -f test.txt
```

#### Paralel:

```bash
go run main.go -f test.txt -p
```

#### Mode background (daemon):

```bash
go run main.go -f test.txt -d
```

#### Lihat log:

```bash
go run main.go -log
```

### 3. Struktur File

- `main.go` : Source code utama
- `go.mod`, `go.sum` : Dependency Go
- `tasks.log` : Log eksekusi utama
- `<task>.log` : Log per task (jika mode paralel)
- `<task>.jmx` : File JMeter yang akan dijalankan
- `<task>.csv` : Hasil output JMeter
- `reports/` : Folder hasil report HTML

### 4. Output & Notifikasi

- Setiap task akan mengirim notifikasi ke Telegram & Discord:
  - Saat semua task mulai dijalankan (serial/paralel)
  - Saat masing-masing task mulai & selesai
  - Saat report selesai dibuat
  - Saat analisis selesai (dengan statistik TPS, error rate, dsb)
- Semua log juga dicatat di file `tasks.log` dan/atau `<task>.log`.

### 5. Contoh File Task

`test.txt`:
```
test
test2
```
Akan menjalankan `test.jmx` dan `test2.jmx` secara berurutan atau paralel.

### 6. .gitignore

File berikut diabaikan dari git:
- Semua file `.txt`, `.jmx`, `.log` (file task, file JMeter, file log)

## Environment Variables & Konfigurasi

- **Token Telegram, Chat ID, Discord Webhook**: Hardcoded di `main.go` (ganti sesuai kebutuhan).
- **JMeter Path**: `/opt/jmeter/bin/jmeter.sh` (ubah di source jika path berbeda).

## Troubleshooting

- Pastikan file `.jmx` dan file daftar task sudah benar.
- Pastikan JMeter dapat dijalankan dari path yang sesuai.
- Cek koneksi internet untuk notifikasi.
- Cek log di `tasks.log` atau `<task>.log` untuk detail error.

## Lisensi

MIT 