package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Command salah, ikuti: go run . path/to/input.cpp")
		return
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Gagal membaca file:", err)
		return
	}

	tokens, ok := MultiDFA(Split(string(data)))
	if !ok {
		fmt.Println("Syntax Error")
		return
	}

	hasil := ""
	for i := 0; i < len(tokens); i++ {
		if i > 0 {
			hasil += ", "
		}
		hasil += tokens[i]
	}
	fmt.Println("[" + hasil + "]")
}
