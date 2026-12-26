package vobject

type ValueType string

const (
	ValueBinary        ValueType = "BINARY"
	ValueBoolean       ValueType = "BOOLEAN"
	ValueCalAddress    ValueType = "CAL-ADDRESS"
	ValueContentID     ValueType = "CONTENT-ID"
	ValueDate          ValueType = "DATE"
	ValueDateTime      ValueType = "DATE-TIME"
	ValueDateAndOrTime ValueType = "DATE-AND-OR-TIME"
	ValueDuration      ValueType = "DURATION"
	ValueFloat         ValueType = "FLOAT"
	ValueInteger       ValueType = "INTEGER"
	ValueLanguageTag   ValueType = "LANGUAGE-TAG"
	ValuePeriod        ValueType = "PERIOD"
	ValuePhoneNumber   ValueType = "PHONE-NUMBER"
	ValueRecur         ValueType = "RECUR"
	ValueText          ValueType = "TEXT"
	ValueTime          ValueType = "TIME"
	ValueTimeStamp     ValueType = "TIMESTAMP"
	ValueUnknown       ValueType = "UNKNOWN"
	ValueURI           ValueType = "URI"
	ValueURL           ValueType = "URL"
	ValueUTCOffset     ValueType = "UTC-OFFSET"
)
