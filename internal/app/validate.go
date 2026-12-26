package app

import (
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/validate"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	calendarBanner     = "iCalendar: "
	cardBanner         = "vCard: "
	noWarnings         = "  No warnings!"
	propertyNotePrefix = ` (property: "`
	propertyNoteSuffix = `")`
)

var levelNames = map[vobject.Level]string{
	vobject.LevelRepaired: "REPAIRED",
	vobject.LevelWarning:  "WARNING",
	vobject.LevelError:    "ERROR",
}

func validateCommand(cli *CLI, document *vobject.Document) (int, error) {
	return cli.reportProblems(document, 0)
}

func repairCommand(cli *CLI, document *vobject.Document) (int, error) {
	code, err := cli.reportProblems(document, vobject.OptionRepair)
	if err != nil {
		return code, err
	}

	cli.write(document.Serialize())

	return code, nil
}

func (c *CLI) reportProblems(document *vobject.Document, options vobject.Options) (int, error) {
	c.logDocumentBanner(document)
	problems, err := validate.Document(document, options)
	if err != nil {
		return exitOK, err
	}

	if len(problems) == 0 {
		c.log(noWarnings, colorDefault)

		return exitOK, nil
	}

	for _, current := range problems {
		c.log("  ["+levelNames[current.Level]+"] "+current.Message+propertyNote(current.Node), colorDefault)
	}

	return exitFailure, nil
}

func (c *CLI) logDocumentBanner(document *vobject.Document) {
	version := ""
	if property := document.FirstProperty(names.Version); property != nil {
		version = property.String()
	}

	switch document.Family() {
	case vobject.FamilyCalendar:
		c.log(calendarBanner+version, colorDefault)
	case vobject.FamilyCard:
		c.log(cardBanner+version, colorDefault)
	}
}

func propertyNote(node vobject.Node) string {
	if property, ok := node.(*vobject.Property); ok {
		return propertyNotePrefix + property.Name() + propertyNoteSuffix
	}

	return ""
}
