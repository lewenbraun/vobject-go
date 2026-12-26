package app

import (
	"errors"
	"io"
	"os"
	"strings"
	"time"

	"github.com/lewenbraun/vobject/internal/vobject"
)

const Version = "5.0.0"

const (
	stdioPath        = "-"
	jsonExtension    = ".json"
	formatJSON       = "json"
	formatMimeDir    = "mimedir"
	exitOK           = 0
	exitUsage        = 1
	exitFailure      = 2
	errorPrefix      = "Error: "
	unknownOption    = "Unknown option: "
	unknownFormat    = "Unknown format: "
	unknownCommand   = "Unknown command: "
	inputRequired    = "Inputfile is a required argument"
	tooManyArguments = "Too many arguments"
)

type usageError struct {
	message string
}

func (e *usageError) Error() string {
	return e.message
}

type CLI struct {
	stdin            io.Reader
	stdout           io.Writer
	stderr           io.Writer
	quiet            bool
	pretty           bool
	forgiving        bool
	format           string
	inputFormat      string
	inputPath        string
	outputPath       string
	timeZone         *time.Location
	windowStart      string
	windowEnd        string
	window           expandWindow
	userHref         string
	availabilityPath string
	oldPath          string
	newPath          string
	messagePath      string
	existingPath     string
	documents        documentSource
}

func Run(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cli := &CLI{stdin: stdin, stdout: stdout, stderr: stderr}

	return cli.main(argv)
}

func (c *CLI) main(argv []string) int {
	parsed := parseArguments(argv)
	_, c.quiet = parsed.option("q")
	c.log(colorize(colorGreen, "sabre/vobject ")+colorize(colorYellow, Version), colorDefault)

	command, code, err := c.prepare(parsed)
	if err != nil {
		c.showHelp()
		c.log(errorPrefix+err.Error(), colorRed)

		return exitUsage
	}

	if command == "" {
		return code
	}

	return c.execute(command)
}

func (c *CLI) prepare(parsed *arguments) (string, int, error) {
	for _, current := range parsed.options {
		done, err := c.applyOption(current)
		if err != nil || done {
			return "", exitOK, err
		}
	}

	return c.readPositional(parsed.positional)
}

func (c *CLI) applyOption(current option) (bool, error) {
	switch current.name {
	case "q":
		return false, nil
	case "h", "help":
		c.showHelp()

		return true, nil
	case "format":
		return false, c.setFormat(current.value)
	case "pretty":
		c.pretty = true
	case "forgiving":
		c.forgiving = true
	case "inputformat":
		return false, c.setInputFormat(current.value)
	case "timezone":
		return false, c.setTimezone(current.value)
	case "user":
		c.userHref = current.value.String()
	case "availability":
		c.availabilityPath = current.value.String()
	default:
		return false, &usageError{message: unknownOption + current.name}
	}

	return false, nil
}

func (c *CLI) setFormat(value optionValue) error {
	if value.isFlag || !knownOutputFormats[value.text] {
		return &usageError{message: unknownFormat + value.String()}
	}

	c.format = value.text

	return nil
}

func (c *CLI) setInputFormat(value optionValue) error {
	inputFormat, known := knownInputFormats[value.text]
	if value.isFlag || !known {
		return &usageError{message: unknownFormat + value.String()}
	}

	c.inputFormat = inputFormat

	return nil
}

func (c *CLI) execute(command string) int {
	if err := c.openOutput(); err != nil {
		c.log(errorPrefix+err.Error(), colorRed)

		return exitFailure
	}

	c.applyDefaultFormats()
	if err := c.prepareWindow(command); err != nil {
		c.log(errorPrefix+err.Error(), colorRed)

		return exitFailure
	}

	if whole, handled := c.wholeInputCommand(command); handled {
		return whole()
	}

	c.documents = newDocumentSource(c)

	return c.runOverDocuments(commands[command])
}

func (c *CLI) openOutput() error {
	if c.outputPath == stdioPath {
		return nil
	}

	file, err := os.Create(c.outputPath)
	if err != nil {
		return err
	}

	c.stdout = file

	return nil
}

func (c *CLI) applyDefaultFormats() {
	if c.inputFormat == "" {
		c.inputFormat = formatForPath(c.inputPath)
	}

	if c.format == "" {
		c.format = formatForPath(c.outputPath)
	}
}

func formatForPath(path string) string {
	if strings.HasSuffix(path, jsonExtension) {
		return formatJSON
	}

	return formatMimeDir
}

func (c *CLI) runOverDocuments(command commandFunc) int {
	finalCode := exitOK
	for {
		document, err := c.documents.next()
		if err != nil {
			return c.failureCode(err, finalCode)
		}

		code, err := command(c, document)
		if err != nil {
			return c.failureCode(err, finalCode)
		}

		if code != exitOK {
			finalCode = code
		}
	}
}

func (c *CLI) failureCode(err error, finalCode int) int {
	var endOfDocument *vobject.EndOfDocumentError
	if errors.As(err, &endOfDocument) {
		return finalCode
	}

	return c.fatalCode(err)
}

func (c *CLI) fatalCode(err error) int {
	c.log(errorPrefix+err.Error(), colorRed)

	return exitFailure
}

func (c *CLI) log(message string, tint color) {
	if c.quiet {
		return
	}

	if tint != colorDefault {
		message = colorize(tint, message)
	}

	_, _ = io.WriteString(c.stderr, message+"\n")
}

func (c *CLI) write(text string) {
	_, _ = io.WriteString(c.stdout, text)
}
