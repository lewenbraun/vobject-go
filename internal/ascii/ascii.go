package ascii

const caseDistance = 'a' - 'A'

func Upper(text string) string {
	return mapBytes(text, upperByte)
}

func Lower(text string) string {
	return mapBytes(text, lowerByte)
}

func mapBytes(text string, transform func(byte) byte) string {
	converted := []byte(text)
	for index, current := range converted {
		converted[index] = transform(current)
	}

	return string(converted)
}

func upperByte(current byte) byte {
	if current >= 'a' && current <= 'z' {
		return current - caseDistance
	}

	return current
}

func lowerByte(current byte) byte {
	if current >= 'A' && current <= 'Z' {
		return current + caseDistance
	}

	return current
}
