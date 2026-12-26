package app

import (
	"github.com/lewenbraun/vobject/internal/freebusy"
	"github.com/lewenbraun/vobject/internal/vobject"
)

func (c *CLI) runFreeBusy() int {
	objects := []*vobject.Document{}
	if c.inputPath != noneArgument {
		documents, err := c.documentsAt(c.inputPath, false)
		if err != nil {
			return c.fatalCode(err)
		}

		objects = documents
	}

	generator := freebusy.New(c.window.start, c.window.end, objects, c.window.timeZone)
	if c.availabilityPath != "" {
		availability, err := c.optionalDocument(c.availabilityPath)
		if err != nil {
			return c.fatalCode(err)
		}

		generator.SetAvailability(availability)
	}

	result, err := generator.Result()
	if err != nil {
		return c.fatalCode(err)
	}

	c.write(result.Serialize())

	return exitOK
}
