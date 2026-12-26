package app

import (
	"github.com/lewenbraun/vobject/internal/itip"
	"github.com/lewenbraun/vobject/internal/vobject"
)

func (c *CLI) runITip() int {
	oldCalendar, err := c.optionalDocument(c.oldPath)
	if err != nil {
		return c.fatalCode(err)
	}

	newCalendar, err := c.optionalDocument(c.newPath)
	if err != nil {
		return c.fatalCode(err)
	}

	messages, err := itip.ParseEvent(newCalendar, c.userHref, oldCalendar)
	if err != nil {
		return c.fatalCode(err)
	}

	for _, message := range messages {
		c.write(message.Document.Serialize())
	}

	return exitOK
}

func (c *CLI) runITipProcess() int {
	calendar, err := c.optionalDocument(c.messagePath)
	if err != nil {
		return c.fatalCode(err)
	}

	message, err := itip.MessageFromCalendar(calendar)
	if err != nil {
		return c.fatalCode(err)
	}

	existing, err := c.optionalDocument(c.existingPath)
	if err != nil {
		return c.fatalCode(err)
	}

	result, err := itip.ProcessMessage(message, existing)
	if err != nil {
		return c.fatalCode(err)
	}

	if result != nil {
		c.write(result.Serialize())
	}

	return exitOK
}

func (c *CLI) optionalDocument(path string) (*vobject.Document, error) {
	if path == noneArgument {
		return nil, nil
	}

	documents, err := c.documentsAt(path, true)
	if err != nil {
		return nil, err
	}

	return documents[0], nil
}
