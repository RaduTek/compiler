package main

import (
	"fmt"
	"math/big"
	"os"
	"strconv"
	"unicode"
)

type TokenType int

const (
	IDENTIFIER TokenType = iota
	CT_INT
	CT_REAL
	CT_CHAR
	CT_STRING
	LACC
	RACC
	END
	COMMA
	SEMICOLON
	RPAR
	LPAR
	LBRACKET
	RBRACKET
	ADD
	SUB
	MUL
	DIV
	DOT
	AND
	OR
	NOT
	NOTEQ
	ASSIGN
	EQUAL
	LESS
	LESSEQ
	GREATER
	GREATEREQ
	BREAK
	CHAR
	DOUBLE
	ELSE
	FOR
	IF
	INT
	RETURN
	STRUCT
	VOID
	WHILE
)

var tokenTypeStrings = map[TokenType]string{
	IDENTIFIER: "IDENTIFIER",
	CT_INT:     "CT_INT",
	CT_REAL:    "CT_REAL",
	CT_CHAR:    "CT_CHAR",
	CT_STRING:  "CT_STRING",
	LACC:       "LACC",
	RACC:       "RACC",
	END:        "END",
	COMMA:      "COMMA",
	SEMICOLON:  "SEMICOLON",
	RPAR:       "RPAR",
	LPAR:       "LPAR",
	LBRACKET:   "LBRACKET",
	RBRACKET:   "RBRACKET",
	ADD:        "ADD",
	SUB:        "SUB",
	MUL:        "MUL",
	DIV:        "DIV",
	DOT:        "DOT",
	AND:        "AND",
	OR:         "OR",
	NOT:        "NOT",
	NOTEQ:      "NOTEQ",
	ASSIGN:     "ASSIGN",
	EQUAL:      "EQUAL",
	LESS:       "LESS",
	LESSEQ:     "LESSEQ",
	GREATER:    "GREATER",
	GREATEREQ:  "GREATEREQ",
	BREAK:      "BREAK",
	CHAR:       "CHAR",
	DOUBLE:     "DOUBLE",
	ELSE:       "ELSE",
	FOR:        "FOR",
	IF:         "IF",
	INT:        "INT",
	RETURN:     "RETURN",
	STRUCT:     "STRUCT",
	VOID:       "VOID",
	WHILE:      "WHILE",
}

var tokenCodeStrings = map[TokenType]string{
	IDENTIFIER: "ID",
	CT_INT:     "CT_INT",
	CT_REAL:    "CT_REAL",
	CT_CHAR:    "CT_CHAR",
	CT_STRING:  "CT_STRING",
	LACC:       "{",
	RACC:       "}",
	END:        "<END>",
	COMMA:      ",",
	SEMICOLON:  ";",
	RPAR:       ")",
	LPAR:       "(",
	LBRACKET:   "[",
	RBRACKET:   "]",
	ADD:        "+",
	SUB:        "-",
	MUL:        "*",
	DIV:        "/",
	DOT:        ".",
	AND:        "&&",
	OR:         "||",
	NOT:        "!",
	NOTEQ:      "!=",
	ASSIGN:     "=",
	EQUAL:      "==",
	LESS:       "<",
	LESSEQ:     "<=",
	GREATER:    ">",
	GREATEREQ:  ">=",
	BREAK:      "break ",
	CHAR:       "char ",
	DOUBLE:     "double ",
	ELSE:       "else ",
	FOR:        "for ",
	IF:         "if ",
	INT:        "int ",
	RETURN:     "return ",
	STRUCT:     "struct ",
	VOID:       "void ",
	WHILE:      "while ",
}

type Token struct {
	typ     TokenType
	value   string
	intVal  int
	realVal float64
	line    int
	next   *Token
}

func tokenError(token *Token, fmtStr string, args ...interface{}) error {
	return fmt.Errorf("error on line %d, %s: %s\n", token.line, tokenTypeStrings[token.typ], fmt.Sprintf(fmtStr, args...))
}

func readByte(file *os.File) (rune, error) {
	var buf [1]byte
	n, err := file.Read(buf[:])
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, fmt.Errorf("EOF")
	}
	return rune(buf[0]), nil
}

func isHexChar(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func readEscape(nextchar func() rune) (rune, error) {
	c := nextchar()

	switch c {
	case 'n':
		return '\n', nil
	case 't':
		return '\t', nil
	case 'r':
		return '\r', nil
	case '\\':
		return '\\', nil
	case '\'':
		return '\'', nil
	case '"':
		return '"', nil
	case '0':
		return '\000', nil
	case 'x':
		// hex escape: \xHH
		var hex string
		for i := 0; i < 2; i++ {
			h := nextchar()
			if !isHexChar(h) {
				return 0, fmt.Errorf("invalid hex escape")
			}
			hex += string(h)
		}
		val, _ := strconv.ParseInt(hex, 16, 32)
		return rune(val), nil
	default:
		return c, nil // unknown esc
	}
}

func idParser(token *Token) *Token {
	switch token.value {
	case "break":
		return &Token{typ: BREAK, line: token.line, next: token.next}
	case "char":
		return &Token{typ: CHAR, line: token.line, next: token.next}
	case "double":
		return &Token{typ: DOUBLE, line: token.line, next: token.next}
	case "else":
		return &Token{typ: ELSE, line: token.line, next: token.next}
	case "for":
		return &Token{typ: FOR, line: token.line, next: token.next}
	case "if":
		return &Token{typ: IF, line: token.line, next: token.next}
	case "int":
		return &Token{typ: INT, line: token.line, next: token.next}
	case "return":
		return &Token{typ: RETURN, line: token.line, next: token.next}
	case "struct":
		return &Token{typ: STRUCT, line: token.line, next: token.next}
	case "void":
		return &Token{typ: VOID, line: token.line, next: token.next}
	case "while":
		return &Token{typ: WHILE, line: token.line, next: token.next}
	default:
		return token
	}
}

func tokenParser(file *os.File) (*Token, error) {
	var lineNum int = 1
	var charNum int = 1
	var startToken *Token = nil
	var cToken *Token = nil
	var state int = 0
	var isEof bool = false

	var char rune
	var acc string = ""
	var err error

	addToken := func(t *Token) {
		if t.line == 0 {
			t.line = lineNum
		}
		t = idParser(t)
		if startToken == nil {
			startToken = t
			cToken = t
		} else {
			cToken.next = t
			cToken = t
		}
	}

	ferror := func(fmtStr string, args ...interface{}) error {
		return fmt.Errorf("%s:%d:%d %s", file.Name(), lineNum, charNum, fmt.Sprintf(fmtStr, args...))
	}

	nextchar := func() {
		char, err = readByte(file)
		if err != nil {
			isEof = true
			char = 0
		}
		charNum++

		if char == '\n' {
			lineNum++
			charNum = 1
		}
	}

	prevchar := func() { file.Seek(-1, 1) }

Loop:
	for {
		if err != nil && err.Error() != "EOF" {
			return nil, err
		}
		
		switch (state) {
		case 0: // initial state
			nextchar()
			if char == ' ' || char == '\t' || char == '\r' || char == '\n' {
				continue
			}

			if unicode.IsLetter(char) || char == '_' {
				// start of identifier
				acc += string(char)
				state = 23
				continue
			}

			if unicode.IsDigit(char) {
				// start of number
				acc += string(char)
				if char == '0' {
					state = 8 // first `0`
				} else {
					state = 1 // first 1-9
				}
				continue
			}

			if char == '\'' {
				state = 13
				continue
			}

			if char == '"' {
				state = 16
				continue
			}
	
			if char == '/' {
				state = 19
				continue
			}

			if char == '{' {
				state = 25
				continue
			}

			if char == '}' {
				state = 26
				continue
			}

			if isEof {
				state = 27
				continue
			}

			if char == ',' {
				state = 28
				continue
			}

			if char == ';' {
				state = 29
				continue
			}

			if char == ')' {
				state = 30
				continue
			}

			if char == '(' {
				state = 31
				continue
			}

			if char == '[' {
				state = 32
				continue
			}

			if char == ']' {
				state = 33
				continue
			}

			if char == '+' {
				state = 34
				continue
			}

			if char == '-' {
				state = 35
				continue
			}

			if char == '*' {
				state = 36
				continue
			}

			if char == '.' {
				state = 38
				continue
			}

			if char == '&' {
				state = 39
				continue
			}

			if char == '|' {
				state = 41
				continue
			}

			if char == '!' {
				state = 43
				continue
			}

			if char == '=' {
				state = 46
				continue
			}

			if char == '<' {
				state = 49
				continue
			}

			if char == '>' {
				state = 52
				continue
			}

			return nil, ferror("unexpected character: '%c'", char)
		
		case 1: // integer part
			nextchar()
			if char == 'e' || char == 'E' {
				acc += string(char)
				state = 4
				continue
			}

			if char == '.' {
				acc += string(char)
				state = 2
				continue
			}

			if unicode.IsDigit(char) {
				acc += string(char)
				continue
			}
			
			prevchar()
			state = 12
			continue

		case 2: // decimal point
			nextchar()
			if unicode.IsDigit(char) {
				acc += string(char)
				state = 3
				continue
			}
			return nil, ferror("bad character: %c, expected digit", char)

		case 3: // fractional part
			nextchar()
			if unicode.IsDigit(char) {
				acc += string(char)
				continue
			}

			if char == 'e' || char == 'E' {
				acc += string(char)
				state = 4
				continue
			}

			prevchar()
			state = 7
			continue

		case 4: // exponent part
			nextchar()
			if unicode.IsDigit(char) {
				acc += string(char)
				state = 6
				continue
			}

			if char == '-' || char == '+' {
				acc += string(char)
				state = 5
				continue
			}

			return nil, ferror("bad character: %c, expected digit or sign", char)

		case 5: // exponent sign
			nextchar()
			if unicode.IsDigit(char) {
				acc += string(char)
				state = 6
				continue
			}

			return nil, ferror("bad character %c, expected digit", char)

		case 6: // exponent digits
			nextchar()
			if unicode.IsDigit(char) {
				acc += string(char)
				continue
			}

			prevchar()
			state = 7
			continue
		
		case 7: // end of real literal
			realVal, _, err := big.ParseFloat(acc, 10, 5, big.RoundingMode(big.Exact))
			if err != nil {
				return nil, err
			}
			realValF, _ := realVal.Float64()
			addToken(&Token{typ: CT_REAL, value: acc, realVal: realValF})
			acc = ""
			state = 0
			continue

		case 8: // 0, hex or octal
			nextchar()
			if char == 'x' || char == 'X' {
				acc += string(char)
				state = 9
				continue
			}

			if char >= '0' && char <= '7' {
				acc += string(char)
				state = 11
				continue
			}

			// literal value 0
			prevchar()
			state = 12
			continue

		case 9: // hex literal start
			nextchar()
			if isHexChar(char) {
				acc += string(char)
				state = 10
				continue
			}

			return nil, ferror("expected hex digit")

		case 10: // hex literal digits
			nextchar()
			if isHexChar(char) {
				acc += string(char)
				continue
			}

			prevchar()
			state = 12
			continue

		case 11: // octal literal digits
			nextchar()
			if char >= '0' && char <= '7' {
				acc += string(char)
				continue
			}

			prevchar()
			state = 12
			continue

		case 12: // end of int literal
			var base int = 10
			if len(acc) >= 2 && acc[0] == '0' {
				if acc[1] == 'x' {
					base = 16
					acc = acc[2:]
				} else {
					base = 8
					acc = acc[1:]
				}
			}
			intVal, err := strconv.ParseInt(acc, base, 32)
			if err != nil {
				return nil, err
			}
			addToken(&Token{typ: CT_INT, value: acc, intVal: int(intVal)})
			acc = ""
			state = 0
			continue

		case 13: // start char const
			nextchar()
			if char == '\'' {
				return nil, ferror("unexpected end of char constant")
			}
			
			var val rune

			if char == '\\' {
				val, err = readEscape(func() rune {
					nextchar()
					return char
				})
				if err != nil {
					return nil, err
				}
			} else {
				val = char
			}

			acc += string(val)
			state = 14
			state = 14
			continue

		case 14: // capture char const value
			nextchar()
			if char == '\'' {
				state = 15
				continue
			}

			return nil, ferror("expected end of character constant")

		case 15: // end char const
			addToken(&Token{typ: CT_CHAR, value: acc})
			acc = ""
			state = 0
			continue

		case 16: // start string const
			nextchar()
			if char == '"' {
				state = 18
				continue
			}

			if char == '\\' {
				val, err := readEscape(func() rune {
					nextchar()
					return char
				})
				if err != nil {
					return nil, err
				}
				acc += string(val)
				continue
			}

			acc += string(char)
			state = 17
			continue

		case 17: // capture string value
			nextchar()
			if char == '"' {
				state = 18
				continue
			}
			
			if char == '\\' {
				val, err := readEscape(func() rune {
					nextchar()
					return char
				})
				if err != nil {
					return nil, err
				}
				acc += string(val)
				continue
			}

			acc += string(char)
			continue

		case 18: // end string value
			addToken(&Token{typ: CT_STRING, value: acc})
			acc = ""
			state = 0
			continue

		case 19: // first `/`
			nextchar()
			if char == '*' {
				state = 21 // multi-line comment
				continue
			}

			if char == '/' {
				state = 22 // single-line comment
				continue
			}

			prevchar()
			state = 37 // DIV
			continue

		case 20: // chars inside multi-line comment
			nextchar()
			if char == '*' {
				state = 21 // possible end of multi-line comment
				continue
			}

			continue

		case 21: // possible end of multi-line comment
			nextchar()
			if char == '/' {
				state = 0 // end of multi-line comment
				continue
			}

			state = 20 // still inside multi-line comment
			continue

		case 22: // chars after inline comment
			nextchar()
			if char == '\n' || char == '\r' || isEof {
				state = 0
			}

			continue

		case 23: // chars of identifier
			nextchar()
			if !(unicode.IsLetter(char) || unicode.IsDigit(char) || char == '_') {
				prevchar()
				state = 24
				continue
			}
			
			acc += string(char)
			continue

		case 24: // end of identifier
			addToken(&Token{typ: IDENTIFIER, value: acc})
			acc = ""
			
			state = 0
			continue

		case 25: // LACC
			addToken(&Token{typ: LACC})
			state = 0
			continue

		case 26: // RACC
			addToken(&Token{typ: RACC})
			state = 0
			continue

		case 27: // END
			addToken(&Token{typ: END})
			state = 0
			break Loop

		case 28: // COMMA
			addToken(&Token{typ: COMMA})
			state = 0
			continue

		case 29: // SEMICOLON
			addToken(&Token{typ: SEMICOLON})
			state = 0
			continue

		case 30: // RPAR
			addToken(&Token{typ: RPAR})
			state = 0
			continue

		case 31: // LPAR
			addToken(&Token{typ: LPAR})
			state = 0
			continue

		case 32: // LBRACKET
			addToken(&Token{typ: LBRACKET})
			state = 0
			continue

		case 33: // RBRACKET
			addToken(&Token{typ: RBRACKET})
			state = 0
			continue

		case 34: // ADD
			addToken(&Token{typ: ADD})
			state = 0
			continue

		case 35: // SUB
			addToken(&Token{typ: SUB})
			state = 0
			continue

		case 36: // MUL
			addToken(&Token{typ: MUL})
			state = 0
			continue

		case 37: // DIV
			addToken(&Token{typ: DIV})
			state = 0
			continue

		case 38: // DOT
			addToken(&Token{typ: DOT})
			state = 0
			continue

		case 39: // intermediate AND
			nextchar()
			if char == '&' {
				state = 40
				continue
			}

			return nil, ferror("unexpected char, expected '&'")

		case 40: // AND
			addToken(&Token{typ: AND})
			state = 0
			continue
		
		case 41: // intermediate OR
			nextchar()
			if char == '|' {
				state = 42
				continue
			}

			return nil, ferror("unexpected char, expected '|'")

		case 42: // OR
			addToken(&Token{typ: OR})
			state = 0
			continue

		case 43: // intermediate NOT or NOTEQ
			nextchar()
			if char == '=' {
				state = 45
				continue
			}

			prevchar()
			state = 44
			continue

		case 44: // NOT
			addToken(&Token{typ: NOT})
			state = 0
			continue

		case 45: // NOTEQ
			addToken(&Token{typ: NOTEQ})
			state = 0
			continue
			
		case 46: // intermediate EQUAL or ASSIGN
			nextchar()
			if char == '=' {
				state = 47
				continue
			}

			prevchar()
			state = 48
			continue

		case 47: // EQUAL
			addToken(&Token{typ: EQUAL})
			state = 0
			continue

		case 48: // ASSIGN
			addToken(&Token{typ: ASSIGN})
			state = 0
			continue

		case 49: // intermediate LESS or LESSEQ
			nextchar()
			if char == '=' {
				state = 51
				continue
			}

			prevchar()
			state = 50
			continue

		case 50: // LESS
			addToken(&Token{typ: LESS})
			state = 0
			continue

		case 51: // LESSEQ
			addToken(&Token{typ: LESSEQ})
			state = 0
			continue

		case 52: // intermediate GREATER or GREATEREQ
			nextchar()
			if char == '=' {
				state = 54
				continue
			}

			prevchar()
			state = 53
			continue

		case 53: // GREATER
			addToken(&Token{typ: GREATER})
			state = 0
			continue

		case 54: // GREATEREQ
			addToken(&Token{typ: GREATEREQ})
			state = 0
			continue

		default:
			return nil, fmt.Errorf("entered unknown state: %d", state)
		}
	}

	return startToken, nil
}

func printTokens(token *Token) {
	for token != nil {
		switch token.typ {
		case IDENTIFIER:
			fmt.Printf("IDENTIFIER: %s\n", token.value)
		case CT_INT:
			fmt.Printf("CT_INT: %d (%s)\n", token.intVal, token.value)
		case CT_REAL:
			fmt.Printf("CT_REAL: %f (%s)\n", token.realVal, token.value)
		case CT_CHAR:
			fmt.Printf("CT_CHAR: '%s'\n", token.value)
		case CT_STRING:
			fmt.Printf("CT_STRING: \"%s\"\n", token.value)
		default:
			fmt.Printf("%s: \"%s\"\n", tokenTypeStrings[token.typ], tokenCodeStrings[token.typ])
		}
		token = token.next
	}
}

func printTokensToCode(token *Token) {
	for token != nil {
		switch token.typ {
		case IDENTIFIER:
			fmt.Printf("%s ", token.value)
		case CT_INT, CT_REAL:
			fmt.Print(token.value)
		case CT_CHAR:
			fmt.Printf("'%s'", token.value)
		case CT_STRING:
			fmt.Printf("\"%s\"", token.value)
		case SEMICOLON, LACC, RACC:
			fmt.Printf("%s\n", tokenCodeStrings[token.typ])
		default:
			fmt.Print(tokenCodeStrings[token.typ])
		}
		token = token.next
	}
}

var currentToken *Token

func consume(tokenType TokenType) bool {
	if currentToken.next.typ == tokenType {
		currentToken = currentToken.next
		return true
	}

	return false
}

func ruleTypeBase() (bool, error) {
	// CHAR | DOUBLE | INT
	if consume(CHAR) || consume(DOUBLE) || consume(INT) {
		return true, nil
	}

	if consume(STRUCT) {
		if !consume(IDENTIFIER) {
			return false, fmt.Errorf("expected identifier after 'struct'")
		}
		return true, nil
	}

	return false, nil
}

func ruleVarDef() (bool, error) {
	// typeBase ID (arrayDecl)? SEMICOLON
	consumed, _ := ruleTypeBase()
	if !consumed {
		return false, nil
	}

	if !consume(IDENTIFIER) {
		return false, fmt.Errorf("expected identifier")
	}

	// optional array declaration
	ruleArrayDecl()

	if !consume(SEMICOLON) {
		return false, fmt.Errorf("expected ';'")
	}

	return true, nil
}

func ruleArrayDecl() (bool, error) {
	// LBRACKET CT_INT RBRACKET
	if !consume(LBRACKET) {
		return false, nil
	}

	consume(CT_INT)

	if !consume(RBRACKET) {
		return false, fmt.Errorf("expected ']'")
	}

	return true, nil
}

func ruleStructDef() (bool, error) {
	// STRUCT ID LACC (varDef)* RACC SEMICOLON
	if !consume(STRUCT) {
		return false, nil
	}

	if !consume(IDENTIFIER) {
		return false, fmt.Errorf("expected identifier")
	}

	if !consume(LACC) {
		return false, fmt.Errorf("expected '{'")
	}

	for {
		if consume(RACC) {
			if !consume(SEMICOLON) {
				return false, fmt.Errorf("expected ';' after struct def")
			}

			return true, nil
		}

		if _, err := ruleVarDef(); err != nil {
			return false, err
		}
	}
}

func ruleFnDef() (bool, error) {
	// (typeBase | VOID) ID LPAR (paramList)? RPAR LACC (varDef)* RACC
	consumed, _ := ruleTypeBase()
	if !consumed || !consume(VOID) {
		return false, nil
	}

	if !consume(IDENTIFIER) {
		return false, fmt.Errorf("expected identifier")
	}

	if !consume(LPAR) {
		return false, fmt.Errorf("expected '('")
	}

	paramConsumed, _ := ruleFnParam()
	for {
		if !consume(COMMA) {
			break
		}

		if !paramConsumed {
			return false, fmt.Errorf("expected parameter after ','")
		}

		paramConsumed, _ = ruleFnParam()
	}
	
	if !consume(RPAR) {
		return false, fmt.Errorf("expected ')'")
	}

	return true, nil
}

func ruleFnParam() (bool, error) {
	// typeBase ID (arrayDecl)? (COMMA typeBase ID (arrayDecl)?)*
	consumed, _ := ruleTypeBase()
	if !consumed {
		return false, nil
	}

	if !consume(IDENTIFIER) {
		return false, fmt.Errorf("expected identifier")
	}

	// optional array declaration
	ruleArrayDecl()

	return true, nil
}

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: lexc <input_file>")
		return
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Printf("Error opening input file: %v\n", err)
		return
	}
	defer file.Close()

	currentToken, err = tokenParser(file)
	if err != nil {
		fmt.Printf("Error parsing tokens: %v\n", err)
		return
	}

	// printTokens(currentToken)

	// fmt.Print("\n")

	// printTokensToCode(currentToken)
}