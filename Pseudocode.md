## Pseudocode Konverter Suhu

Program ini mengonversi suhu dari satuan **Celcius** ke **Fahrenheit**, **Kelvin**, atau **Reamur** dengan validasi input dan perulangan program.

```text
PROGRAM KonverterSuhu

KAMUS
    ulang          : string
    valid          : boolean
    pilihan        : integer
    celcius, hasil : float

ALGORITMA
    ulang <- "y"

    WHILE ulang == "y" OR ulang == "Y" DO
        valid <- FALSE

        { Validasi menu pilihan }
        WHILE NOT valid DO
            OUTPUT("CONVERTER SUHU by UlRich")
            OUTPUT("1. Celcius ke Fahrenheit")
            OUTPUT("2. Celcius ke Kelvin")
            OUTPUT("3. Celcius ke Reamur")
            OUTPUT("Pilih konversi (1-3): ")
            INPUT(pilihan)

            IF pilihan berupa angka AND pilihan >= 1 AND pilihan <= 3 THEN
                valid <- TRUE
            ELSE
                OUTPUT("[Error] Pilihan tidak valid! Masukkan angka 1, 2, atau 3.")
            ENDIF
        ENDWHILE

        { Input dan validasi suhu Celcius }
        OUTPUT("Masukkan suhu dalam Celcius: ")
        INPUT(celcius)

        WHILE celcius bukan angka OR celcius < -273.15 DO
            OUTPUT("[Error] Input harus angka >= -273.15! Masukkan ulang: ")
            INPUT(celcius)
        ENDWHILE

        { Proses konversi suhu }
        IF pilihan == 1 THEN
            hasil <- (celcius * 9 / 5) + 32
            OUTPUT(celcius, " C = ", hasil, " Fahrenheit")
        ELSE IF pilihan == 2 THEN
            hasil <- celcius + 273.15
            OUTPUT(celcius, " C = ", hasil, " Kelvin")
        ELSE
            hasil <- celcius * 4 / 5
            OUTPUT(celcius, " C = ", hasil, " Reamur")
        ENDIF

        OUTPUT("Hitung lagi? (y/n): ")
        INPUT(ulang)
    ENDWHILE

    OUTPUT("Program selesai.")
ENDPROGRAM
```
