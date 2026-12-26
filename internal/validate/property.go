package validate

import (
	"encoding/hex"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/mimedir"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	controlCharacterPrefix = "Property contained a control character (0x"
	notUTF8Prefix          = "Property is not valid UTF-8! "
	invalidNamePrefix      = "The property name: "
	invalidNameSuffix      = " contains invalid characters. Only A-Z, 0-9 and - are allowed"
	encodingNotValidCard4  = "ENCODING parameter is not valid in vCard 4."
	encodingTransformed    = "ENCODING=BASE64 has been transformed to ENCODING=B."
	encodingNotValidSuffix = " is not valid for this document type."
)

var (
	forbiddenControlChars = regexp.MustCompile(`[\x00-\x08\x0B-\x0C\x0E\x0F]`)
	reportedControlChars  = regexp.MustCompile(`[\x00-\x08\x0B-\x0C\x0E-\x1F\x7F]`)
	validPropertyName     = regexp.MustCompile(`^[A-Z0-9-]+$`)
	invalidNameChars      = regexp.MustCompile(`[^A-Z0-9-]`)
)

var allowedEncodings = map[vobject.Kind][]string{
	vobject.KindICalendar20: {names.Encoding8Bit, names.EncodingBase64},
	vobject.KindVCard21:     {names.EncodingQuotedPrintable, names.EncodingBase64, names.Encoding8Bit},
	vobject.KindVCard30:     {names.EncodingB},
}

func property(target *vobject.Property, options vobject.Options) []vobject.Problem {
	problems := []vobject.Problem{}
	problems = append(problems, propertyEncodingUTF8(target, options)...)
	problems = append(problems, propertyName(target, options)...)
	problems = append(problems, propertyEncodingParameter(target, options)...)
	if validator, ok := target.Codec().(vobject.Validator); ok {
		problems = append(problems, validator.Validate(target, options)...)
	}

	return problems
}

func propertyEncodingUTF8(target *vobject.Property, options vobject.Options) []vobject.Problem {
	oldValue := target.EncodeRaw()
	if isUTF8(oldValue) {
		return nil
	}

	level := vobject.LevelError
	if options.Repair() {
		_ = target.DecodeRaw(convertToUTF8(oldValue))
		level = vobject.LevelRepaired
	}

	return []vobject.Problem{problem(level, utf8Message(oldValue), target)}
}

func isUTF8(text string) bool {
	return !forbiddenControlChars.MatchString(text) && utf8.ValidString(text)
}

func convertToUTF8(text string) string {
	if !utf8.ValidString(text) {
		text = mimedir.DecodeISO88591(text)
	}

	return reportedControlChars.ReplaceAllString(text, "")
}

func utf8Message(oldValue string) string {
	if control := reportedControlChars.FindString(oldValue); control != "" {
		return controlCharacterPrefix + hex.EncodeToString([]byte(control)) + ")"
	}

	return notUTF8Prefix + oldValue
}

func propertyName(target *vobject.Property, options vobject.Options) []vobject.Problem {
	if validPropertyName.MatchString(target.Name()) {
		return nil
	}

	message := invalidNamePrefix + target.Name() + invalidNameSuffix
	if options.Repair() {
		repaired := ascii.Upper(strings.ReplaceAll(target.Name(), "_", "-"))
		target.Rename(invalidNameChars.ReplaceAllString(repaired, ""))
	}

	return []vobject.Problem{problem(options.FailureLevel(), message, target)}
}

func propertyEncodingParameter(target *vobject.Property, options vobject.Options) []vobject.Problem {
	encoding := target.Parameter(names.ParamEncoding)
	if encoding == nil {
		return nil
	}

	kind := target.Root().Kind()
	if kind == vobject.KindVCard40 {
		return []vobject.Problem{failure(encodingNotValidCard4, target)}
	}

	problems := []vobject.Problem{}
	encodingName := ascii.Upper(encoding.Value())
	if kind == vobject.KindVCard30 && options.Repair() && encodingName == names.EncodingBase64 {
		target.SetParameter(names.ParamEncoding, []string{names.EncodingB})
		encodingName = names.EncodingB
		problems = append(problems, problem(vobject.LevelRepaired, encodingTransformed, target))
	}

	if allowed, known := allowedEncodings[kind]; known && !contains(allowed, encodingName) {
		problems = append(problems, failure("ENCODING="+encodingName+encodingNotValidSuffix, target))
	}

	return problems
}

func contains(candidates []string, wanted string) bool {
	for _, candidate := range candidates {
		if candidate == wanted {
			return true
		}
	}

	return false
}
