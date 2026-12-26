package itip

import (
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/schema"
	"github.com/lewenbraun/vobject/internal/vobject"
)

func ProcessMessage(message *Message, existing *vobject.Document) (*vobject.Document, error) {
	if message.Component != names.VEvent || message.Method == nil {
		return nil, nil
	}

	switch *message.Method {
	case MethodRequest:
		return processRequest(message, existing), nil
	case MethodCancel:
		return processCancel(message, existing), nil
	case MethodReply:
		return processReply(message, existing)
	}

	return nil, nil
}

func processRequest(message *Message, existing *vobject.Document) *vobject.Document {
	if existing == nil {
		existing = schema.Calendar.NewDocumentWith(nil)
	}

	for _, component := range existing.Components() {
		_ = existing.Remove(component)
	}

	for _, component := range message.Document.Components() {
		existing.Add(component.Clone())
	}

	return existing
}

func processCancel(message *Message, existing *vobject.Document) *vobject.Document {
	if existing == nil {
		return nil
	}

	for _, event := range vevents(&existing.Component) {
		event.ReplaceProperty(names.Status, statusCancelled)
		event.ReplaceProperty(names.Sequence, sequenceText(message.Sequence))
	}

	return existing
}
