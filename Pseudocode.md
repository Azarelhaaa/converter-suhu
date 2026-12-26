PROGRAM KonverterSuhu

RUMUS
    ulang   : string
    valid   : boolean
    pilihan : integer
    celcius : real
    hasil   : real

ALGORITMA
    ulang ← "y"

    WHILE ulang = "y" OR ulang = "Y" DO
        valid ← false

        // 1. Validasi pilihan menu
        WHILE NOT valid DO
            OUTPUT "CONVERTER SUHU by UlRich"
            OUTPUT "1. Celcius ke Fahrenheit"
            OUTPUT "2. Celcius ke Kelvin"
            OUTPUT "3. Celcius ke Reamur"
            OUTPUT "Pilih konversi (1-3): "
            INPUT pilihan

            IF input berupa angka AND pilihan >= 1 AND pilihan <= 3 THEN
                valid ← true
            ELSE
                buang sisa input
                OUTPUT "[Error] Pilihan tidak valid! Masukkan angka 1, 2, atau 3."
            ENDIF
        ENDWHILE

        // 2. Validasi input suhu
        OUTPUT "Masukkan suhu dalam Celcius: "
        REPEAT
            INPUT celcius
            IF input bukan angka OR celcius < -273.15 THEN
                buang sisa input
                OUTPUT "[Error] Input harus angka >= -273.15! Masukkan ulang: "
            ENDIF
        UNTIL input berupa angka AND celcius >= -273.15

        // 3. Proses hitung dan cetak hasil
        IF pilihan = 1 THEN
            hasil ← (celcius * 9 / 5) + 32
            OUTPUT celcius, " C = ", hasil, " Fahrenheit"
        ELSE IF pilihan = 2 THEN
            hasil ← celcius + 273.15
            OUTPUT celcius, " C = ", hasil, " Kelvin"
        ELSE
            hasil ← celcius * 4 / 5
            OUTPUT celcius, " C = ", hasil, " Reamur"
        ENDIF

        OUTPUT "Hitung lagi? (y/n): "
        INPUT ulang
    ENDWHILE

    OUTPUT "Program selesai."
END PROGRAM
