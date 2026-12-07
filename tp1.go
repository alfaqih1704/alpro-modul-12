package main

import "fmt"

func main() {
	var hargaMakanan, jumlahItem, totalAwal, totalAkhir int

	fmt.Scan(&hargaMakanan)
	for hargaMakanan != 0 {
		jumlahItem++
		totalAwal += hargaMakanan
		fmt.Scan(&hargaMakanan)
	}

	totalAkhir = totalAwal
	if totalAwal >= 100000 {
		totalAkhir = totalAwal * 90 / 100
	}

	fmt.Println(jumlahItem, totalAwal, totalAkhir)
}