# Aplikasi Konverter Suhu

Aplikasi berbasis teks (CLI) dengan bahasa Go untuk mengubah suhu Celcius ke Fahrenheit, Kelvin, atau Reamur. Dibuat sebagai Tugas Proyek mata kuliah Berpikir Komputasional dan Pengenalan Pemrograman, Prodi S1 Teknologi Informasi, TA 2026/2027 Semester Ganjil.

## Fitur

- Konversi Celcius ke Fahrenheit, Kelvin, dan Reamur
- Pengecekan pilihan menu (1 sampai 3)
- Pengecekan suhu: harus angka dan tidak di bawah nol mutlak (-273.15 °C)
- Hasil ditampilkan dengan 2 angka di belakang koma
- Bisa menghitung berulang kali

## Rumus

| Konversi | Rumus |
| --- | --- |
| Fahrenheit | C × 9/5 + 32 |
| Kelvin | C + 273.15 |
| Reamur | C × 4/5 |

## Cara menjalankan

Pastikan Go sudah terpasang, lalu jalankan:

```bash
go run main.go
```

## Contoh penggunaan

```text
CONVERTER SUHU by UlRich
1. Celcius ke Fahrenheit
2. Celcius ke Kelvin
3. Celcius ke Reamur
Pilih konversi (1-3): 1
Masukkan suhu dalam Celcius: 100
Hasil: 100.00 C = 212.00 Fahrenheit

Hitung lagi? (y/n): n
Program selesai.
```

## Flowchart

![Flowchart konverter suhu](flowchart-konverter-suhu.jpg)

## Anggota kelompok

- Ulrich Azarel (110022600074)
- Naqya
