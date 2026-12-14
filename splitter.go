package main

func Split(kode string) []string {
	output := []string{}
	temp := ""

	for i := 0; i < len(kode); i++ {
		c := rune(kode[i])

		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			if temp != "" {
				output = append(output, temp)
				temp = ""
			}
		} else if c == '+' || c == '-' || c == '*' || c == '/' || c == '=' || c == '(' || c == ')' || c == ';' {
			if temp != "" {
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
