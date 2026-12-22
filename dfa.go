package main

type Token = string

var keywords = []string{"int", "float", "char", "if", "else", "while", "for", "return"}

func isHuruf(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isAngka(c byte) bool {
	return c >= '0' && c <= '9'
}

func dfaKeyword(s string) string {
	for i := 0; i < len(keywords); i++ {
		kata := keywords[i]
		if len(s) != len(kata) {
			continue
		}

		state := 0
		for j := 0; j < len(s); j++ {
			if s[j] == kata[state] {
				state++
			}
		}

		if state == len(kata) {
			return "KEYWORD"
		}
	}
	return ""
}

func dfaVariable(s string) string {
	state := 0
	for i := 0; i < len(s); i++ {
		if state == 0 && isHuruf(s[i]) {
			state = 1
		} else if state == 1 && (isHuruf(s[i]) || isAngka(s[i])) {
			state = 1
		} else {
			return ""
		}
	}
	if state == 1 {
		return "VAR"
	}
	return ""
}

func dfaInteger(s string) string {
	state := 0
	for i := 0; i < len(s); i++ {
		if isAngka(s[i]) {
			state = 1
		} else {
			return ""
		}
	}
	if state == 1 {
		return "INT_LIT"
	}
	return ""
}

func dfaAssignOp(s string) string {
	state := 0
	for i := 0; i < len(s); i++ {
		if state == 0 && s[i] == '=' {
			state = 1
		} else {
			return ""
		}
	}
	if state == 1 {
		return "ASSIGN"
	}
	return ""
}

func dfaArithOp(s string) string {
	state := 0
	for i := 0; i < len(s); i++ {
		if state == 0 && (s[i] == '+' || s[i] == '-' || s[i] == '*' || s[i] == '/') {
			state = 1
		} else {
			return ""
		}
	}
	if state == 1 {
		return "ARITH_OP"
	}
	return ""
}

func dfaDelimiter(s string) string {
	state := 0
	for i := 0; i < len(s); i++ {
		if state == 0 && s[i] == '(' {
			state = 1
		} else if state == 0 && s[i] == ')' {
			state = 2
		} else if state == 0 && s[i] == ';' {
			state = 3
		} else {
			return ""
		}
	}
	if state == 1 {
		return "LPAREN"
	} else if state == 2 {
		return "RPAREN"
	} else if state == 3 {
		return "SEMI"
	}
	return ""
}

func MultiDFA(words []string) ([]Token, bool) {
	tokens := []Token{}

	if len(words) == 0 {
		return nil, false
	}

	for i := 0; i < len(words); i++ {
		token := dfaKeyword(words[i])
		if token == "" {
			token = dfaVariable(words[i])
		}
		if token == "" {
			token = dfaInteger(words[i])
		}
		if token == "" {
			token = dfaAssignOp(words[i])
		}
		if token == "" {
			token = dfaArithOp(words[i])
		}
		if token == "" {
			token = dfaDelimiter(words[i])
		}

		if token == "" {
			return nil, false
		}
		if token == "VAR" && !(i+1 < len(words) && words[i+1] == "=") {
			token = "ID"
		}
		tokens = append(tokens, token)
	}

	return tokens, true
}