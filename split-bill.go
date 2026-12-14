package main

import "fmt"

//struct
type SplitBill struct {
	Name   string // nama pelanggan
	Pesanan float64 // total pesanan pribadi
	Tagihan float64 // total tagihan yang harus dibayar
	Lunas bool // status pembayaran
}

// fungsi untuk menghitung total tagihan yang harus dibayar
func bacaAngka(pesan string, min float64, maks float64) float64 {
	var n float64
	for {
		fmt.Print(pesan)
		_, err := fmt.Scan(&n)
		if err != nil {
			if n >= min && n <= maks {
				return n
			}
			fmt.Println("angka harus antara %.0f dan %.0f!\n", min, maks)
		} else {
			var buang string
			_, err2 := fmt.Scan(&buang)
			if err2 != nil {
				return min
			}
			fmt.Println("Input tidak valid, silakan masukkan angka!")
		}
	}
}	
		