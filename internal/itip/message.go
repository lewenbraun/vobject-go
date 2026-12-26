package itip

import (
	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/schema"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	MethodRequest = "REQUEST"
	MethodCancel  = "CANCEL"
	MethodReply   = "REPLY"
)

type Message struct {
	UID               string
	Component         string
	Method            *string
	Sequence          *int64
	Sender            string
	SenderName        *string
	Recipient         string
	RecipientName     *string
	Document          *vobject.Document
	SignificantChange bool
}

func MessageFromCalendar(calendar *vobject.Document) (*Message, error) {
	message := &Message{Component: names.VEvent, Document: calendar, SignificantChange: true}
	if method := calendar.FirstProperty(names.Method); method != nil {
		message.Method = stringPointer(rawValue(method))
	}

	main := firstVEvent(&calendar.Component)
	if main == nil {
		message.UID = schema.GeneratedUID()

		return message, nil
	}

	uid := main.FirstProperty(names.UID)
	if uid == nil {
		return nil, vobject.NewFailure(uidRequired)
	}

	message.UID = rawValue(uid)
	message.Sequence = sequenceOf(main)
	if message.Method != nil && *message.Method == MethodReply {
		return message, fillReplyParties(message, main)
	}

	return message, nil
}

func sequenceOf(event *vobject.Component) *int64 {
	sequence := event.FirstProperty(names.Sequence)
	if sequence == nil {
		return nil
	}

	number := coerce.ParseInt(rawValue(sequence))

	return &number
}

func fillReplyParties(message *Message, main *vobject.Component) error {
	attendee := main.FirstProperty(names.Attendee)
	organizer := main.FirstProperty(names.Organizer)
	if attendee == nil || organizer == nil {
		return vobject.NewFailure(replyPartiesRequired)
	}

	message.Sender = rawValue(attendee)
	message.SenderName = parameterText(attendee, names.ParamCN)
	message.Recipient = rawValue(organizer)
	message.RecipientName = parameterText(organizer, names.ParamCN)

	return nil
}
