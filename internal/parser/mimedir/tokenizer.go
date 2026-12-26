package mimedir

import "strings"

type tokenKind uint8

const (
	tokenNone tokenKind = iota
	tokenPropertyName
	tokenPropertyValue
	tokenParameterName
	tokenParameterValue
)

const (
	strictNameChars    = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-."
	forgivingNameChars = strictNameChars + "_/"
	parameterNameChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-"
	unsafeValueChars   = "\";:,"
	valueTerminators   = ";:,"
	quote              = '"'
)

type token struct {
	kind     tokenKind
	text     string
	leadByte byte
}

type lineTokenizer struct {
	line      string
	nameChars string
	position  int
	tokens    []token
}

func tokenize(line string, forgiving bool) []token {
	tokenizer := &lineTokenizer{line: line, nameChars: strictNameChars, tokens: []token{}}
	if forgiving {
		tokenizer.nameChars = forgivingNameChars
	}

	for tokenizer.position < len(line) {
		tokenizer.step()
	}

	return tokenizer.tokens
}

func (t *lineTokenizer) step() {
	if t.propertyName() || t.propertyValue() || t.parameterName() || t.parameterValue() {
		return
	}

	t.position++
}

func (t *lineTokenizer) emit(kind tokenKind, text string, leadByte byte, next int) bool {
	t.tokens = append(t.tokens, token{kind: kind, text: text, leadByte: leadByte})
	t.position = next

	return true
}

func (t *lineTokenizer) propertyName() bool {
	if t.position != 0 {
		return false
	}

	end := t.scan(0, t.nameChars)
	if end == 0 || !t.byteIn(end, ";:") {
		return false
	}

	return t.emit(tokenPropertyName, t.line[:end], 0, end)
}

func (t *lineTokenizer) propertyValue() bool {
	if t.position == 0 || t.line[t.position-1] != ':' {
		return false
	}

	return t.emit(tokenPropertyValue, t.line[t.position:], 0, len(t.line))
}

func (t *lineTokenizer) parameterName() bool {
	if t.line[t.position] != ';' {
		return false
	}

	end := t.scan(t.position+1, parameterNameChars)
	if end == t.position+1 || !t.byteIn(end, "=;:") {
		return false
	}

	return t.emit(tokenParameterName, t.line[t.position+1:end], 0, end)
}

func (t *lineTokenizer) parameterValue() bool {
	lead := t.line[t.position]
	if lead != '=' && lead != ',' {
		return false
	}

	start := t.position + 1
	if end, ok := t.unquotedValueEnd(start); ok {
		return t.emit(tokenParameterValue, t.line[start:end], lead, end)
	}

	if end, ok := t.quotedValueEnd(start); ok {
		return t.emit(tokenParameterValue, t.line[start:end], lead, end)
	}

	return false
}

func (t *lineTokenizer) unquotedValueEnd(start int) (int, bool) {
	end := start
	for end < len(t.line) && !strings.ContainsRune(unsafeValueChars, rune(t.line[end])) {
		end++
	}

	return end, t.byteIn(end, valueTerminators)
}

func (t *lineTokenizer) quotedValueEnd(start int) (int, bool) {
	if start >= len(t.line) || t.line[start] != quote {
		return 0, false
	}

	closing := strings.IndexByte(t.line[start+1:], quote)
	if closing < 1 {
		return 0, false
	}

	end := start + 1 + closing + 1

	return end, t.byteIn(end, valueTerminators)
}

func (t *lineTokenizer) scan(start int, allowed string) int {
	end := start
	for end < len(t.line) && strings.ContainsRune(allowed, rune(t.line[end])) {
		end++
	}

	return end
}

func (t *lineTokenizer) byteIn(position int, set string) bool {
	return position < len(t.line) && strings.ContainsRune(set, rune(t.line[position]))
}
