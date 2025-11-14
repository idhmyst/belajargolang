package main

import "fmt"

func main1() {

		var i8 int8 = 18
	var i16 int16 = 16384
	var i32 int32 = -32000
	var i64 int64 = 6400000000
	var i int = 100000


	var u8 uint8 = 18
	var u16 uint16 = 16384
	var u32 uint32 = 32000
	var u64 uint64 = 6400000000
	var u uint = 100000

	fmt.Println("Signed Integer Types:")
fmt.Printf("int8 : %\n", i8)
fmt.Printf("int16 : %\n", i16)
fmt.Printf("int32 : %\n", i32)
fmt.Printf("int64 : %\n", i64)
fmt.Printf("int : %\n", i)

	fmt.Println("Unsigned Integer Types:")
fmt.Printf("uint8 : %\n", u8)
fmt.Printf("uint16 : %\n", u16)
fmt.Printf("uint32 : %\n", u32)
fmt.Printf("uint64 : %\n", u64)
fmt.Printf("uint : %\n", u)	
}