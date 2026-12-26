package validate

import (
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	supportedCalendarVersion = "2.0"
	onlyVersion2Supported    = "Only iCalendar version 2.0 as defined in rfc5545 is supported."
	severalMasterObjects     = "More than one master object was found for the object with UID "
	needsOneComponent        = "An iCalendar object must have at least 1 component."
	calDAVSameUID            = "A calendar object on a CalDAV server may only have components with the same UID."
	calDAVNeedsComponent     = "A calendar object on a CalDAV server must have at least 1 component (VTODO, VEVENT, VJOURNAL)."
	calDAVOneType            = "A calendar object on a CalDAV server may only have 1 type of component (VEVENT, VTODO or VJOURNAL)."
	calDAVNoMethod           = "A calendar object on a CalDAV server MUST NOT have a METHOD property."
)

var scheduledComponents = map[string]bool{names.VEvent: true, names.VTodo: true, names.VJournal: true}

func calendar(document *vobject.Document, options vobject.Options) ([]vobject.Problem, error) {
	return component(&document.Component, options)
}

type uidUsage struct {
	count      int
	masterSeen bool
}

type calendarSurvey struct {
	uids           map[string]*uidUsage
	uidOrder       []string
	componentCount int
	componentTypes []string
	problems       []vobject.Problem
}

func calendarChecks(document *vobject.Document, options vobject.Options) []vobject.Problem {
	problems := versionCheck(document)
	survey := surveyCalendar(document)
	problems = append(problems, survey.problems...)
	if survey.componentCount == 0 {
		problems = append(problems, failure(needsOneComponent, document))
	}

	if options&vobject.OptionProfileCalDAV != 0 {
		problems = append(problems, calDAVChecks(document, survey)...)
	}

	return problems
}

func versionCheck(document *vobject.Document) []vobject.Problem {
	version := document.FirstProperty(names.Version)
	if version == nil || version.String() == supportedCalendarVersion {
		return []vobject.Problem{}
	}

	return []vobject.Problem{failure(onlyVersion2Supported, document)}
}

func surveyCalendar(document *vobject.Document) *calendarSurvey {
	survey := &calendarSurvey{uids: map[string]*uidUsage{}, componentTypes: []string{}, problems: []vobject.Problem{}}
	for _, child := range document.Components() {
		survey.componentCount++
		if scheduledComponents[child.Name()] {
			survey.record(document, child)
		}
	}

	return survey
}

func (s *calendarSurvey) record(document *vobject.Document, child *vobject.Component) {
	s.componentTypes = append(s.componentTypes, child.Name())
	uid := propertyText(child, names.UID)
	isMaster := !child.Has(names.RecurrenceID)
	usage, seen := s.uids[uid]
	if !seen {
		s.uids[uid] = &uidUsage{count: 1, masterSeen: isMaster}
		s.uidOrder = append(s.uidOrder, uid)

		return
	}

	usage.count++
	if isMaster && usage.masterSeen {
		s.problems = append(s.problems, failure(severalMasterObjects+uid, document))
	}

	usage.masterSeen = usage.masterSeen || isMaster
}

func calDAVChecks(document *vobject.Document, survey *calendarSurvey) []vobject.Problem {
	problems := []vobject.Problem{}
	if len(survey.uids) > 1 {
		problems = append(problems, failure(calDAVSameUID, document))
	}

	if len(survey.componentTypes) == 0 {
		problems = append(problems, failure(calDAVNeedsComponent, document))
	}

	if distinctCount(survey.componentTypes) > 1 {
		problems = append(problems, failure(calDAVOneType, document))
	}

	if document.Has(names.Method) {
		problems = append(problems, failure(calDAVNoMethod, document))
	}

	return problems
}

func distinctCount(values []string) int {
	seen := map[string]bool{}
	for _, value := range values {
		seen[value] = true
	}

	return len(seen)
}

func propertyText(component *vobject.Component, name string) string {
	property := component.FirstProperty(name)
	if property == nil {
		return ""
	}

	return property.String()
}
