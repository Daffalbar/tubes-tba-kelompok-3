package main

import "fmt"

func main() {
	kode := "total = (harga + 500) * jumlah;"
	fmt.Print(splitter(kode))
}

func splitter(kode string) []string {
	output := []string{}
	temp := ""

	for i:=0; i< len(kode); i++{
		c:= rune(kode[i])

		if c == ' ' {
			if temp != ""{
				output = append(output, temp)
				temp = ""
			}
		} else if c == '+' || c == '-' || c == '*' || c== '/' || c == '=' || c == '(' || c== ')' || c == ';' {
			if temp != ""{
				output = append(output, temp)
				temp = ""
			}
			output = append(output, string(c))
		} else {
			temp += string(c)
		}
	}

	if temp != "" {
		output = append(output, temp)
	}

	return output
}