package uid

import (
	"crypto/rand"
	"fmt"
	"regexp"
)

const (
	versionNibbleMask = 0x0F
	versionFour       = 0x40
	variantMask       = 0x3F
	variantRFC4122    = 0x80
)

var uuidPattern = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)

var New = func() string {
	var raw [16]byte
	_, _ = rand.Read(raw[:])
	raw[6] = raw[6]&versionNibbleMask | versionFour
	raw[8] = raw[8]&variantMask | variantRFC4122

	return fmt.Sprintf("%x-%x-%x-%x-%x", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:16])
}

func IsValid(candidate string) bool {
	return uuidPattern.MatchString(candidate)
}
