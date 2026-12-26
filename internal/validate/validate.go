package validate

import (
	"github.com/lewenbraun/vobject/internal/vobject"
)

func Document(document *vobject.Document, options vobject.Options) ([]vobject.Problem, error) {
	if document.Family() == vobject.FamilyCard {
		return card(document, options)
	}

	return calendar(document, options)
}

func problem(level vobject.Level, message string, node vobject.Node) vobject.Problem {
	return vobject.Problem{Level: level, Message: message, Node: node}
}

func failure(message string, node vobject.Node) vobject.Problem {
	return problem(vobject.LevelError, message, node)
}
