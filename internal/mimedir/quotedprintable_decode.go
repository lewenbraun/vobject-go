package mimedir

const (
	quotedPrintableEscape = '='
	carriageReturn        = '\r'
	lineFeed              = '\n'
)

func DecodeQuotedPrintable(encoded string) string {
	decoder := quotedPrintableDecoder{input: encoded, output: make([]byte, 0, len(encoded))}
	for decoder.position < len(decoder.input) {
		decoder.step()
	}

	return string(decoder.output)
}

type quotedPrintableDecoder struct {
	input    string
	output   []byte
	position int
}

func (d *quotedPrintableDecoder) step() {
	if d.input[d.position] != quotedPrintableEscape {
		d.copyByte()

		return
	}

	if d.decodeHexPair() {
		return
	}

	d.skipSoftLineBreak()
}

func (d *quotedPrintableDecoder) copyByte() {
	d.output = append(d.output, d.input[d.position])
	d.position++
}

func (d *quotedPrintableDecoder) decodeHexPair() bool {
	if d.position+2 >= len(d.input) {
		return false
	}

	high, highOK := hexValue(d.input[d.position+1])
	low, lowOK := hexValue(d.input[d.position+2])
	if !highOK || !lowOK {
		return false
	}

	d.output = append(d.output, high<<4|low)
	d.position += 3

	return true
}

func (d *quotedPrintableDecoder) skipSoftLineBreak() {
	cursor := d.position + 1
	for cursor < len(d.input) && (d.input[cursor] == ' ' || d.input[cursor] == '\t') {
		cursor++
	}

	switch {
	case cursor >= len(d.input):
		d.position = cursor
	case d.input[cursor] == carriageReturn && cursor+1 < len(d.input) && d.input[cursor+1] == lineFeed:
		d.position = cursor + 2
	case d.input[cursor] == carriageReturn || d.input[cursor] == lineFeed:
		d.position = cursor + 1
	default:
		d.copyByte()
	}
}

func hexValue(current byte) (byte, bool) {
	switch {
	case current >= '0' && current <= '9':
		return current - '0', true
	case current >= 'a' && current <= 'f':
		return current - 'a' + 10, true
	case current >= 'A' && current <= 'F':
		return current - 'A' + 10, true
	}

	return 0, false
}
