package main

import "fmt"


func tabungan(n int) int {
    if n <= 0 {
        return 0
    }

    if n%2 == 0 {
        return 2*n + tabungan(n-1)
    }
    return n + tabungan(n-1)
}

func main() {
    P := 3
    n := 5 + P

    total := tabungan(n)

    fmt.Printf("Nilai P: %d\n", P)
    fmt.Printf("Jumlah hari (n): %d\n", n)
    fmt.Printf("Total koin tabungan: %d\n", total)
}