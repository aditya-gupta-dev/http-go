package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("file.txt")
	if err != nil {
		panic(err)
	}

	var buffer [8]byte

	for {
		_, err := file.Read(buffer[:])
		if err != nil {
			fmt.Println(err)
			break
		}
		fmt.Printf("%s\n", buffer)
	}
}
