package vobject

import (
	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/names"
)

var guessedParameterNames = map[string]string{
	"7-BIT": names.ParamEncoding, "QUOTED-PRINTABLE": names.ParamEncoding, "BASE64": names.ParamEncoding,
	"WORK": names.ParamType, "HOME": names.ParamType, "PREF": names.ParamType, "DOM": names.ParamType,
	"INTL": names.ParamType, "POSTAL": names.ParamType, "PARCEL": names.ParamType, "VOICE": names.ParamType,
	"FAX": names.ParamType, "MSG": names.ParamType, "CELL": names.ParamType, "PAGER": names.ParamType,
	"BBS": names.ParamType, "MODEM": names.ParamType, "CAR": names.ParamType, "ISDN": names.ParamType,
	"VIDEO": names.ParamType, "AOL": names.ParamType, "APPLELINK": names.ParamType, "ATTMAIL": names.ParamType,
	"CIS": names.ParamType, "EWORLD": names.ParamType, "INTERNET": names.ParamType, "IBMMAIL": names.ParamType,
	"MCIMAIL": names.ParamType, "POWERSHARE": names.ParamType, "PRODIGY": names.ParamType, "TLX": names.ParamType,
	"X400": names.ParamType, "GIF": names.ParamType, "CGM": names.ParamType, "WMF": names.ParamType,
	"BMP": names.ParamType, "DIB": names.ParamType, "PICT": names.ParamType, "TIFF": names.ParamType,
	"PDF": names.ParamType, "PS": names.ParamType, "JPEG": names.ParamType, "MPEG": names.ParamType,
	"MPEG2": names.ParamType, "AVI": names.ParamType, "QTIME": names.ParamType, "WAVE": names.ParamType,
	"PCM": names.ParamType, "AIFF": names.ParamType, "X509": names.ParamType, "PGP": names.ParamType,
	"INLINE": names.ParamValue, "URL": names.ParamValue, "CONTENT-ID": names.ParamValue, "CID": names.ParamValue,
}

func GuessParameterName(value string) string {
	return guessedParameterNames[ascii.Upper(value)]
}
