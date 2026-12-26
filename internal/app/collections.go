package app

import (
	"bytes"
	"errors"
	"io"
	"os"
	"regexp"

	"github.com/lewenbraun/vobject/internal/birthday"
	"github.com/lewenbraun/vobject/internal/parser/mimedir"
	"github.com/lewenbraun/vobject/internal/split"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	splitCommandName     = "split"
	birthdaysCommandName = "birthdays"
)

var calendarStart = regexp.MustCompile(`(?i)^(\x{FEFF})?BEGIN:VCALENDAR`)

func (c *CLI) wholeInputCommand(command string) (func() int, bool) {
	switch command {
	case splitCommandName:
		return c.runSplit, true
	case birthdaysCommandName:
		return c.runBirthdays, true
	case itipCommandName:
		return c.runITip, true
	case itipProcessCommandName:
		return c.runITipProcess, true
	case freebusyCommandName:
		return c.runFreeBusy, true
	}

	return nil, false
}

func (c *CLI) runSplit() int {
	content, err := c.readWholeInput()
	if err != nil {
		return c.fatalCode(err)
	}

	documents, err := c.splitDocuments(content)
	for _, document := range documents {
		c.write(document.Serialize())
	}
	if err != nil {
		return c.fatalCode(err)
	}

	return exitOK
}

func (c *CLI) splitDocuments(content []byte) ([]*vobject.Document, error) {
	if calendarStart.Match(content) {
		return split.Calendars(bytes.NewReader(content), c.parserOptions())
	}

	return split.Cards(bytes.NewReader(content), c.parserOptions())
}

func (c *CLI) runBirthdays() int {
	content, err := c.readWholeInput()
	if err != nil {
		return c.fatalCode(err)
	}

	cards, err := split.Cards(bytes.NewReader(content), c.parserOptions())
	if err != nil {
		return c.fatalCode(err)
	}

	calendar, err := birthday.Calendar(cards)
	if err != nil {
		return c.fatalCode(err)
	}

	c.write(calendar.Serialize())

	return exitOK
}

func (c *CLI) documentsAt(path string, firstOnly bool) ([]*vobject.Document, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, vobject.NewInvalidDataError(cannotOpenPrefix + path)
	}

	defer func() { _ = file.Close() }()

	return readDocuments(mimedir.New(file, c.parserOptions()), firstOnly)
}

func readDocuments(parser *mimedir.Parser, firstOnly bool) ([]*vobject.Document, error) {
	documents := []*vobject.Document{}
	for {
		document, err := parser.Parse()
		var endOfDocument *vobject.EndOfDocumentError
		if errors.As(err, &endOfDocument) && len(documents) > 0 {
			return documents, nil
		}

		if err != nil {
			return nil, err
		}

		documents = append(documents, document)
		if firstOnly {
			return documents, nil
		}
	}
}

func (c *CLI) readWholeInput() ([]byte, error) {
	input, err := c.openInput()
	if err != nil {
		return nil, err
	}

	return io.ReadAll(input)
}
