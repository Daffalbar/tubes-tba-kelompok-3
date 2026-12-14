package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Penggunaan: go run . path/to/input.cpp")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Gagal membaca file:", err)
		os.Exit(1)
	}

	tokens, ok := MultiDFA(Split(string(data)))
	if !ok {
		fmt.Println("Syntax Error")
		os.Exit(1)
	}

	fmt.Println("[" + strings.Join(tokens, ", ") + "]")
}
