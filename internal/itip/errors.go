package itip

import "github.com/lewenbraun/vobject/internal/vobject"

const (
	sameUIDRequired       = "If a calendar contained more than one event, they must have the same UID."
	dtstartRequired       = "An event MUST have a DTSTART property."
	sameOrganizerRequired = "Every instance of the event must have the same organizer."
	uidRequired           = "An event MUST have a UID property."
	replyPartiesRequired  = "A reply MUST have an ATTENDEE and an ORGANIZER property."
	partstatRequired      = "A reply attendee MUST have a PARTSTAT parameter."
)

type BrokerError struct {
	vobject.Failure
}

func newError(message string) *BrokerError {
	return &BrokerError{Failure: *vobject.NewFailure(message)}
}

type SameOrganizerError struct {
	BrokerError
}

func newSameOrganizerError() *SameOrganizerError {
	return &SameOrganizerError{BrokerError: *newError(sameOrganizerRequired)}
}
