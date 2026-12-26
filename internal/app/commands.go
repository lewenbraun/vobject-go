package app

import "github.com/lewenbraun/vobject/internal/vobject"

type commandFunc func(cli *CLI, document *vobject.Document) (int, error)

var commands = map[string]commandFunc{
	"validate":     validateCommand,
	"repair":       repairCommand,
	"convert":      convert,
	"color":        colorCommand,
	"expand":       expandCommand,
	"split":        nil,
	"birthdays":    nil,
	"itip":         nil,
	"itip-process": nil,
	"freebusy":     nil,
}

const expandCommandName = "expand"
