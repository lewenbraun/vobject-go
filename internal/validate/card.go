package validate

import (
	"strings"

	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/uid"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	unsupportedCardVersion = "Only vcard version 4.0 (RFC6350), version 3.0 (RFC2426) or version 2.1 (icm-vcard-2.1) are supported."
	cardDAVRejects21       = "CardDAV servers are not allowed to accept vCard 2.1."
	cardDAVNeedsUID        = "vCards on CardDAV servers MUST have a UID property."
	uidRecommended         = "Adding a UID to a vCard property is recommended."
	fullNameRequired       = "The FN property must appear in the VCARD component exactly 1 time"
	fallbackCardVersion    = "2.1"
	cardVersion21          = "2.1"
	cardVersion30          = "3.0"
	cardVersion40          = "4.0"
	structuredSeparator    = ";"
)

func card(document *vobject.Document, options vobject.Options) ([]vobject.Problem, error) {
	ownProblems := cardVersionChecks(document, options)
	ownProblems = append(ownProblems, cardUIDCheck(document, options)...)
	ownProblems = append(ownProblems, cardFullNameCheck(document, options)...)
	inherited, err := component(&document.Component, options)
	if err != nil {
		return nil, err
	}

	return append(inherited, ownProblems...), nil
}

func cardVersionChecks(document *vobject.Document, options vobject.Options) []vobject.Problem {
	problems := []vobject.Problem{}
	versions := document.Select(names.Version)
	if len(versions) != 1 {
		return problems
	}

	version := propertyText(&document.Component, names.Version)
	if version != cardVersion21 && version != cardVersion30 && version != cardVersion40 {
		problems = append(problems, failure(unsupportedCardVersion, document))
		if options.Repair() {
			document.ReplaceProperty(names.Version, fallbackCardVersion)
		}
	}

	if version == cardVersion21 && options&vobject.OptionProfileCardDAV != 0 {
		problems = append(problems, failure(cardDAVRejects21, document))
	}

	return problems
}

func cardUIDCheck(document *vobject.Document, options vobject.Options) []vobject.Problem {
	if document.Has(names.UID) {
		return []vobject.Problem{}
	}

	level, message := vobject.LevelWarning, uidRecommended
	if options&vobject.OptionProfileCardDAV != 0 {
		level, message = vobject.LevelError, cardDAVNeedsUID
	}

	if options.Repair() {
		document.ReplaceProperty(names.UID, uid.New())
		level = vobject.LevelRepaired
	}

	return []vobject.Problem{problem(level, message, document)}
}

func cardFullNameCheck(document *vobject.Document, options vobject.Options) []vobject.Problem {
	fullNames := document.Select(names.FullName)
	if len(fullNames) == 1 {
		return []vobject.Problem{}
	}

	level := vobject.LevelError
	if options.Repair() && len(fullNames) == 0 && repairFullName(document) {
		level = vobject.LevelRepaired
	}

	return []vobject.Problem{problem(level, fullNameRequired, document)}
}

func repairFullName(document *vobject.Document) bool {
	if document.Has(names.Name) {
		document.FirstProperty(names.Name).MarkSelectionAccessed()
		document.ReplaceProperty(names.FullName, fullNameFromName(propertyText(&document.Component, names.Name)))

		return true
	}

	for _, source := range []string{names.Organization, names.Nickname, names.Email} {
		if document.Has(source) {
			document.FirstProperty(source).MarkSelectionAccessed()
			document.ReplaceProperty(names.FullName, propertyText(&document.Component, source))

			return true
		}
	}

	return false
}

func fullNameFromName(structuredName string) string {
	pieces := strings.Split(structuredName, structuredSeparator)
	if len(pieces) > 1 && pieces[1] != "" {
		return pieces[1] + " " + pieces[0]
	}

	return pieces[0]
}
