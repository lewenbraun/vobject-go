package vobject

type Level int

const (
	LevelRepaired Level = 1
	LevelWarning  Level = 2
	LevelError    Level = 3
)

type Problem struct {
	Level   Level
	Message string
	Node    Node
}

type Options uint8

const (
	OptionRepair Options = 1 << iota
	OptionProfileCardDAV
	OptionProfileCalDAV
)

func (o Options) Repair() bool {
	return o&OptionRepair != 0
}

func (o Options) FailureLevel() Level {
	if o.Repair() {
		return LevelRepaired
	}

	return LevelError
}

type Validator interface {
	Validate(property *Property, options Options) []Problem
}
