package main

import "fmt"

func rataRata(nilai [5]int) float64 {
    total := 0
    for i := 0; i < len(nilai); i++ {
        total += nilai[i]
    }
    return float64(total) / float64(len(nilai))
}

func jumlahRemedial(nilai [5]int) int {
    jumlah := 0
    for i := 0; i < len(nilai); i++ {
        if nilai[i] < 65 {
            jumlah++
        }
    }
    return jumlah
}

func main() {
    P := 3
    nilai := [5]int{70, 55, 80, 60, 90 + P}

    rata := rataRata(nilai)
    remedial := jumlahRemedial(nilai)

    fmt.Printf("Nilai P: %d\n", P)
    fmt.Printf("Rata-rata nilai: %.2f\n", rata)
    fmt.Printf("Jumlah mahasiswa remedial: %d\n", remedial)
    fmt.Println("Daftar mahasiswa remedial:")

    
    for i := 0; i < len(nilai); i++ {
        if nilai[i] < 65 {
            fmt.Printf("- Mahasiswa ke-%d: %d\n", i+1, nilai[i])
        }
    }
}