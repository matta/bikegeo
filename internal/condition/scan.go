// Splitting a condition's text into tokens: words, numbers, quoted text, and
// symbols.

package condition

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

type tokenKind int

const (
	endToken tokenKind = iota
	wordToken
	keywordToken
	numberToken
	textToken
	symbolToken
	// invalidToken can't be read as any other kind. Its mistake is reported
	// only if parsing reaches it, so an earlier mistake is reported first.
	invalidToken
)

type token struct {
	kind   tokenKind
	offset int
	// source is the token as written.
	source string
	// text is a keyword in lower case, or quoted text without its quotes.
	text    string
	number  float64
	mistake *Error // set only on an invalidToken
}

func (t token) end() int { return t.offset + len(t.source) }

// describe names the token for an error message.
func (t token) describe() string {
	if t.kind == endToken {
		return "the end"
	}
	return strconv.Quote(t.source)
}

// scan returns the first token of text at or after offset.
func scan(text string, offset int) token {
	for offset < len(text) && strings.IndexByte(" \t\r\n", text[offset]) >= 0 {
		offset++
	}
	rest := text[offset:]
	switch {
	case rest == "":
		return token{kind: endToken, offset: offset}
	case rest[0] == '\'':
		return scanText(rest, offset)
	case rest[0] == '"':
		return token{kind: invalidToken, offset: offset, source: `"`, mistake: newError(UnexpectedText, offset,
			`text goes in single quotes, as in 'text', and a column name in none, but found a double quote`)}
	case isDigit(rest[0]), rest[0] == '.' && len(rest) > 1 && isDigit(rest[1]):
		return scanNumber(rest, offset)
	case isWordByte(rest[0]) && rest[0] != '.':
		source := rest[:wordLength(rest)]
		if isKeyword(source) {
			return token{kind: keywordToken, offset: offset, source: source, text: strings.ToLower(source)}
		}
		return token{kind: wordToken, offset: offset, source: source}
	}
	if len(rest) >= 2 {
		if _, ok := operators[rest[:2]]; ok {
			return token{kind: symbolToken, offset: offset, source: rest[:2]}
		}
	}
	// Step by character, since one outside ASCII takes several bytes.
	_, size := utf8.DecodeRuneInString(rest)
	return token{kind: symbolToken, offset: offset, source: rest[:size]}
}

func scanText(rest string, offset int) token {
	for i := 1; i < len(rest); i++ {
		if rest[i] != '\'' {
			continue
		}
		if i+1 < len(rest) && rest[i+1] == '\'' {
			i++
			continue
		}
		return token{kind: textToken, offset: offset, source: rest[:i+1], text: strings.ReplaceAll(rest[1:i], "''", "'")}
	}
	return token{kind: invalidToken, offset: offset, source: rest, mistake: newError(UnterminatedText, offset,
		"the text starting here has no closing quote; write two single quotes for one inside it")}
}

// scanNumber takes everything up to the next space or symbol as one number, so
// that 60mm is one bad number rather than 60 and a stray word.
func scanNumber(rest string, offset int) token {
	length := wordLength(rest)
	if exponent := rest[length-1]; (exponent == 'e' || exponent == 'E') && length+1 < len(rest) &&
		(rest[length] == '+' || rest[length] == '-') && isDigit(rest[length+1]) {
		length += 1 + wordLength(rest[length+1:])
	}
	source := rest[:length]
	number, err := strconv.ParseFloat(source, 64)
	// ParseFloat also reads Go's hexadecimal numbers.
	if err != nil || strings.ContainsAny(source, "xX") {
		return token{kind: invalidToken, offset: offset, source: source, mistake: newError(InvalidNumber, offset,
			"%q is not a number; write it with digits and no unit, as in 60 or 1.5, and put text in single quotes", source)}
	}
	return token{kind: numberToken, offset: offset, source: source, number: number}
}

func wordLength(text string) int {
	length := 0
	for length < len(text) && isWordByte(text[length]) {
		length++
	}
	return length
}

func isWordByte(b byte) bool {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' || b == '_' || b == '.' || isDigit(b)
}

func isDigit(b byte) bool { return '0' <= b && b <= '9' }
