package mimedir

import "encoding/base64"

const (
	base64Padding   = '='
	base64Alphabet  = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	base64GroupSize = 4
	maxPadding      = 2
)

func DecodeBase64Strict(encoded string) ([]byte, bool) {
	cleaned, paddingCount, ok := collectBase64Symbols(encoded)
	if !ok || !paddingIsValid(len(cleaned), paddingCount) {
		return nil, false
	}

	decoded, err := base64.RawStdEncoding.DecodeString(string(cleaned))
	if err != nil {
		return nil, false
	}

	return decoded, true
}

func collectBase64Symbols(encoded string) ([]byte, int, bool) {
	symbols := make([]byte, 0, len(encoded))
	paddingCount := 0
	for index := range len(encoded) {
		current := encoded[index]
		switch {
		case current == base64Padding:
			paddingCount++
		case isBase64Whitespace(current):
			continue
		case !isBase64Symbol(current) || paddingCount > 0:
			return nil, 0, false
		default:
			symbols = append(symbols, current)
		}
	}

	return symbols, paddingCount, true
}

func paddingIsValid(symbolCount, paddingCount int) bool {
	if symbolCount%base64GroupSize == 1 {
		return false
	}

	if paddingCount == 0 {
		return true
	}

	return paddingCount <= maxPadding && (symbolCount+paddingCount)%base64GroupSize == 0
}

func isBase64Whitespace(current byte) bool {
	return current == ' ' || current == '\t' || current == '\r' || current == '\n'
}

func isBase64Symbol(current byte) bool {
	for index := range len(base64Alphabet) {
		if base64Alphabet[index] == current {
			return true
		}
	}

	return false
}

func EncodeBase64(raw []byte) string {
	return base64.StdEncoding.EncodeToString(raw)
}
