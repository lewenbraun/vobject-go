package app

import (
	"io"
	"os"

	"github.com/lewenbraun/vobject/internal/jcal"
	"github.com/lewenbraun/vobject/internal/parser/mimedir"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	cannotOpenPrefix = "Cannot open \""
)

type documentSource interface {
	next() (*vobject.Document, error)
}

type lazySource struct {
	cli    *CLI
	parser documentSource
}

func newDocumentSource(cli *CLI) documentSource {
	return &lazySource{cli: cli}
}

func (s *lazySource) next() (*vobject.Document, error) {
	if s.parser == nil {
		parser, err := s.open()
		if err != nil {
			return nil, err
		}

		s.parser = parser
	}

	return s.parser.next()
}

func (s *lazySource) open() (documentSource, error) {
	input, err := s.cli.openInput()
	if err != nil {
		return nil, err
	}

	if s.cli.inputFormat == formatJSON {
		return &jsonSource{input: input}, nil
	}

	return &mimeDirSource{parser: mimedir.New(input, s.cli.parserOptions())}, nil
}

func (c *CLI) openInput() (io.Reader, error) {
	if c.inputPath == stdioPath {
		return c.stdin, nil
	}

	file, err := os.Open(c.inputPath)
	if err != nil {
		return nil, vobject.NewInvalidDataError(cannotOpenPrefix + c.inputPath)
	}

	return file, nil
}

func (c *CLI) parserOptions() mimedir.Option {
	if c.forgiving {
		return mimedir.OptionForgiving
	}

	return 0
}

type jsonSource struct {
	input    io.Reader
	consumed bool
}

func (s *jsonSource) next() (*vobject.Document, error) {
	if s.consumed {
		return nil, vobject.NewEndOfDocumentError()
	}

	s.consumed = true
	tree, err := jcal.ParseTree(s.input)
	if err != nil {
		return jcal.Document(nil)
	}

	return jcal.Document(tree)
}

type mimeDirSource struct {
	parser *mimedir.Parser
}

func (s *mimeDirSource) next() (*vobject.Document, error) {
	return s.parser.Parse()
}
