package itip

import (
	"slices"
	"time"

	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	masterInstance      = "master"
	scheduleAgentServer = "SERVER"
	scheduleAgentClient = "CLIENT"
	partstatNeedsAction = "NEEDS-ACTION"
	partstatDeclined    = "DECLINED"
	statusCancelled     = "CANCELLED"
)

type instanceStatus struct {
	id       string
	partstat string
}

type attendeeInfo struct {
	href      string
	instances []instanceStatus
	name      *string
	forceSend *string
}

func (a *attendeeInfo) setInstance(id, partstat string) {
	for index := range a.instances {
		if a.instances[index].id == id {
			a.instances[index].partstat = partstat

			return
		}
	}

	a.instances = append(a.instances, instanceStatus{id: id, partstat: partstat})
}

func (a *attendeeInfo) clone() *attendeeInfo {
	copied := *a
	copied.instances = slices.Clone(a.instances)

	return &copied
}

type eventInstance struct {
	id    string
	event *vobject.Component
}

type eventInfo struct {
	uid                    string
	seenUID                bool
	organizer              *string
	organizerName          *string
	organizerScheduleAgent string
	organizerForceSend     *string
	instances              []eventInstance
	attendees              []*attendeeInfo
	sequence               *string
	exdate                 []string
	timezone               *time.Location
	significantChangeHash  string
	status                 *string
}

func emptyEventInfo() *eventInfo {
	return &eventInfo{organizerScheduleAgent: scheduleAgentServer, attendees: []*attendeeInfo{}, exdate: []string{}}
}

func (info *eventInfo) attendee(href string) *attendeeInfo {
	for _, candidate := range info.attendees {
		if candidate.href == href {
			return candidate
		}
	}

	return nil
}

func (info *eventInfo) instance(id string) *vobject.Component {
	for _, candidate := range info.instances {
		if candidate.id == id {
			return candidate.event
		}
	}

	return nil
}

func (info *eventInfo) setInstance(id string, event *vobject.Component) {
	for index := range info.instances {
		if info.instances[index].id == id {
			info.instances[index].event = event

			return
		}
	}

	info.instances = append(info.instances, eventInstance{id: id, event: event})
}

func (info *eventInfo) clone() *eventInfo {
	copied := *info
	copied.instances = slices.Clone(info.instances)
	copied.exdate = slices.Clone(info.exdate)
	copied.attendees = make([]*attendeeInfo, 0, len(info.attendees))
	for _, attendee := range info.attendees {
		copied.attendees = append(copied.attendees, attendee.clone())
	}

	return &copied
}

func (info *eventInfo) organizerIs(user string) bool {
	return info.organizer != nil && *info.organizer == user
}

func (info *eventInfo) organizerText() string {
	if info.organizer == nil {
		return ""
	}

	return *info.organizer
}

func (info *eventInfo) statusIs(status string) bool {
	return info.status != nil && *info.status == status
}
