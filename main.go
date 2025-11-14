package main

import "fmt"

func main() {
	//deklrasi var data type
	var name string = "Idham"
	var age int = 17
	city := "Tegal"
	year := 2025

	const pi = 3.14
	 //short declaration
	 fmt.Println("Nama saya adalah", name)
	 fmt.Println("Umur saya adalah", age)
	 fmt.Println("Saya tinggal di", city)
	 fmt.Println("Tahun sekarang adalah", year)
	 fmt.Println("Nilai pi adalah", pi)

	 //pi = 3.15 // akan error karena konstanta tidak bisa diubah nilainya
}
