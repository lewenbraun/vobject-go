package timezone

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lewenbraun/vobject/internal/coerce"
	"github.com/lewenbraun/vobject/internal/names"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const (
	gmtOffsetPrefix   = "GMT"
	systemVPrefix     = "SystemV/"
	sarajevoMarker    = "Sarajevo"
	sarajevoZone      = "Europe/Sarajevo"
	minutesPerHour    = 60
	secondsPerMinute  = 60
	offsetHourDigits  = 2
	microsoftLisbonID = 2
)

var (
	gmtOffsetPattern    = regexp.MustCompile(`^GMT(\+|-)([0-9]{4})$`)
	microsoftTZPatterns = []*regexp.Regexp{
		regexp.MustCompile(`^\((UTC|GMT)(\+|-)[\d]{2}:[\d]{2}\) (.*)`),
		regexp.MustCompile(`^\((UTC|GMT)(\+|-)[\d]{2}\.[\d]{2}\) (.*)`),
	}
)

func Find(tzid string, calendar *vobject.Component) *time.Location {
	if location := findByIdentifier(tzid); location != nil {
		return location
	}

	if location := findByAlias(tzid); location != nil {
		return location
	}

	if location := guessFromCalendar(tzid, calendar); location != nil {
		return location
	}

	return time.UTC
}

func findByIdentifier(tzid string) *time.Location {
	if tzid == "" || tzid[0] == '(' {
		return nil
	}

	if match := gmtOffsetPattern.FindStringSubmatch(tzid); match != nil {
		return fixedOffset(match[1], match[2])
	}

	if !knownIdentifiers[tzid] && !compatibilityIdentifiers[tzid] {
		return nil
	}

	return load(tzid)
}

func fixedOffset(sign, digits string) *time.Location {
	hours, _ := strconv.Atoi(digits[:offsetHourDigits])
	minutes, _ := strconv.Atoi(digits[offsetHourDigits:])
	seconds := (hours*minutesPerHour + minutes) * secondsPerMinute
	if sign == "-" {
		seconds = -seconds
	}

	return time.FixedZone(sign+digits[:offsetHourDigits]+":"+digits[offsetHourDigits:], seconds)
}

func load(identifier string) *time.Location {
	location, err := time.LoadLocation(identifier)
	if err != nil {
		return nil
	}

	return location
}

func findByAlias(tzid string) *time.Location {
	if target, known := aliasTable[tzid]; known {
		return load(target)
	}

	for _, pattern := range microsoftTZPatterns {
		match := pattern.FindStringSubmatch(tzid)
		if match == nil {
			continue
		}

		if target, known := aliasTable[match[3]]; known {
			return load(target)
		}
	}

	return nil
}

func guessFromCalendar(tzid string, calendar *vobject.Component) *time.Location {
	if calendar == nil {
		return nil
	}

	for _, node := range calendar.Select(names.VTimeZone) {
		definition, ok := node.(*vobject.Component)
		if !ok || propertyText(definition, names.TZID) != tzid {
			continue
		}

		if location := guessFromDefinition(definition); location != nil {
			return location
		}
	}

	return nil
}

func guessFromDefinition(definition *vobject.Component) *time.Location {
	if location := guessFromLicLocation(definition); location != nil {
		return location
	}

	return guessFromMicrosoftID(definition)
}

func guessFromLicLocation(definition *vobject.Component) *time.Location {
	if !definition.Has(names.XLicLocation) {
		return nil
	}

	lic := strings.TrimPrefix(propertyText(definition, names.XLicLocation), systemVPrefix)

	return Find(lic, nil)
}

func guessFromMicrosoftID(definition *vobject.Component) *time.Location {
	if !definition.Has(names.XMicrosoftCDOTZ) {
		return nil
	}

	exchangeID := int(coerce.ParseInt(propertyText(definition, names.XMicrosoftCDOTZ)))
	if exchangeID == microsoftLisbonID && strings.Contains(propertyText(definition, names.TZID), sarajevoMarker) {
		return load(sarajevoZone)
	}

	if target, known := microsoftExchangeZones[exchangeID]; known {
		return load(target)
	}

	return nil
}

func propertyText(component *vobject.Component, name string) string {
	property := component.FirstProperty(name)
	if property == nil {
		return ""
	}

	return property.String()
}
