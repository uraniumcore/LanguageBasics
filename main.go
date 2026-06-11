package main

import (
	"fmt"
	"strconv"
)

func main() {
	// === Variables & Constants ===

	var name = "Arno"
	var age = 20

	fmt.Println(name, age)

	name1 := "Arno"
	age1 := 20

	fmt.Println(name1, age1)

	// == Zero values ==

	// int			0
	// float64		0.0
	// bool			false
	// string		""
	// pointer		nil
	// slice		nil
	// map			nil

	var i int
	fmt.Println(i)

	// == Constants ==
	const Pi = 3.14159
	const AppName string = "MyApp"

	fmt.Println(Pi, AppName)

	const (
		Host = "localhost"
		Port = 8080
	)

	// = iota =

	const (
		Pending = iota
		Running
		Finished
	)
	fmt.Println(Pending, Running, Finished)

	// Custom increments
	const (
		KB = 1 << (10 * iota)
		MB
		GB
	)
	fmt.Println(KB, MB, GB)

	// == Scope ==
	// a variable is only visible within its scope

	// == Shadowing
	// an inner variable can hide an outer variable

	// === Data Types ===

	// int,  int8,  int16,  int32,  int64 	<- all integers
	// uint, uint8, uint16, uint32, uint64	<- non-negative integers

	// byte
	type Byte = uint8

	// float32, float64

	// complex64, complex128
	c := complex(3, 4)
	fmt.Println(c)
	fmt.Println(real(c), imag(c))

	// boolean
	var isAdmin bool = true
	fmt.Println(isAdmin)

	// rune
	type Rune = int32
	r := 'A'
	fmt.Printf("%T\n", r)

	// iterating a string
	for _, r := range "Hello" {
		fmt.Printf("%c ", r)
	}

	// string
	lang := "Go"
	fmt.Println(lang)
	// strings are immutable

	// Raw String Literals
	text1 := `
	Hello
	World
	Go`
	fmt.Println(text1)

	// Interpreted String Literals
	text2 := "Hello\nWorld"
	fmt.Println(text2)

	// Type Conversion
	// go does not perform implicit numeric conversions
	var x int = 10
	var y float64 = float64(x)
	fmt.Println(y)

	a := 10
	b := 3
	fmt.Println(float64(a) / float64(b))
	fmt.Println(a / b)

	// String Conversion
	// import "strconv"

	// number to string
	s := strconv.Itoa(42)
	fmt.Println(s)

	// string to number
	n, err := strconv.Atoi("42")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(n)

	// === Commands & Docs ===
	// go install golang.org/x/tools/cmd/godoc@latest
	// godoc -http=:6060
	// local documentation
}
