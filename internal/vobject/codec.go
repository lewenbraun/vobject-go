package vobject

type Codec interface {
	ValueType(property *Property) ValueType
	Delimiter(propertyName string) string
	DecodeRaw(property *Property, raw string) error
	EncodeRaw(property *Property) string
	AssignParts(property *Property, parts []string)
}

type QuotedPrintableDecoder interface {
	DecodeQuotedPrintable(property *Property, raw string)
}

type LineSerializer interface {
	SerializeLine(property *Property) (string, bool)
}

type ParameterLister interface {
	SerializedParameters(property *Property) []*Parameter
}

type ValueParameterRefresher interface {
	RefreshAfterValueParameter(property *Property)
}
