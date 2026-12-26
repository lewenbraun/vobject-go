package vobject

type Failure struct {
	message string
}

func NewFailure(message string) *Failure {
	return &Failure{message: message}
}

func (f *Failure) Error() string {
	return f.message
}

type InvalidDataError struct {
	Failure
}

func NewInvalidDataError(message string) *InvalidDataError {
	return &InvalidDataError{Failure: Failure{message: message}}
}

type ParseError struct {
	Failure
}

func NewParseError(message string) *ParseError {
	return &ParseError{Failure: Failure{message: message}}
}

type EndOfDocumentError struct {
	Failure
}

func NewEndOfDocumentError() *EndOfDocumentError {
	return &EndOfDocumentError{Failure: Failure{message: "End of document reached prematurely"}}
}
