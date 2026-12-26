package app

import (
	"github.com/lewenbraun/vobject/internal/ascii"
	"github.com/lewenbraun/vobject/internal/cardconvert"
	"github.com/lewenbraun/vobject/internal/jcal"
	"github.com/lewenbraun/vobject/internal/vobject"
)

const cannotConvertPrefix = "You cannot convert a "

var versionTargets = map[string]vobject.Kind{
	formatVCard21: vobject.KindVCard21,
	formatVCard30: vobject.KindVCard30,
	formatVCard40: vobject.KindVCard40,
}

var forcedFamilies = map[string]vobject.Family{
	formatJCard: vobject.FamilyCard,
	formatJCal:  vobject.FamilyCalendar,
}

func convert(cli *CLI, document *vobject.Document) (int, error) {
	if family, forced := forcedFamilies[cli.format]; forced && document.Family() != family {
		return exitOK, vobject.NewFailure(cannotConvertPrefix + ascii.Lower(document.Name()) + " to " + cli.format)
	}

	converted, err := convertVersion(cli, document)
	if err != nil {
		return exitOK, err
	}

	if cli.wantsJSON() {
		return exitOK, cli.writeJSON(converted)
	}

	cli.write(converted.Serialize())

	return exitOK, nil
}

func convertVersion(cli *CLI, document *vobject.Document) (*vobject.Document, error) {
	target, wanted := versionTargets[cli.format]
	if cli.wantsJSON() && document.Family() == vobject.FamilyCard {
		target, wanted = vobject.KindVCard40, true
	}

	if !wanted {
		return document, nil
	}

	return cardconvert.Convert(document, target)
}

func (c *CLI) wantsJSON() bool {
	return c.format == formatJSON || c.format == formatJCard || c.format == formatJCal
}

func (c *CLI) writeJSON(document *vobject.Document) error {
	tree, err := jcal.Tree(document)
	if err != nil {
		return err
	}

	encoded, err := jcal.Encode(tree, c.pretty)
	if err != nil {
		return nil
	}

	c.write(encoded)

	return nil
}
