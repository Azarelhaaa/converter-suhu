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

## Pseudocode

```text
Program KonverterSuhu
kamus
    ulang: string
    valid: boolean
    pilihan: integer
    celcius, hasil: float
algoritma
    ulang = "y"

    while ulang == "y" or ulang == "Y" do
        valid = false

        while not valid do
            output("CONVERTER SUHU by UlRich")
            output("1. Celcius ke Fahrenheit")
            output("2. Celcius ke Kelvin")
            output("3. Celcius ke Reamur")
            output("Pilih konversi (1-3): ")
            input(pilihan)
            if input berupa angka and pilihan >= 1 and pilihan <= 3 then
                valid = true
            else
                output("[Error] Pilihan tidak valid! Masukkan angka 1, 2, atau 3.")
            endif
        endwhile

        output("Masukkan suhu dalam Celcius: ")
        input(celcius)
        while input bukan angka or celcius < -273.15 do
            output("[Error] Input harus angka >= -273.15! Masukkan ulang: ")
            input(celcius)
        endwhile

        if pilihan == 1 then
            hasil = (celcius * 9 / 5) + 32
            output(celcius, " C = ", hasil, " Fahrenheit")
        else if pilihan == 2 then
            hasil = celcius + 273.15
            output(celcius, " C = ", hasil, " Kelvin")
        else
            hasil = celcius * 4 / 5
            output(celcius, " C = ", hasil, " Reamur")
        endif

        output("Hitung lagi? (y/n): ")
        input(ulang)
    endwhile

    output("Program selesai.")
endprogram
```

## Anggota kelompok

- Ulrich Azarel (110022600074)
- Naqya Khalisa (110022600005)
