package app

func (c *CLI) showHelp() {
	c.log("Usage:", colorYellow)
	c.log("  vobject [options] command [arguments]", colorDefault)
	c.log("", colorDefault)
	c.showOptionsHelp()
	c.showCommandsHelp()
	c.log(helpFooter, colorDefault)
	c.showExamplesHelp()
}

func (c *CLI) showOptionsHelp() {
	c.log("Options:", colorYellow)
	c.log(colorize(colorGreen, "  -q            ")+"Don't output anything.", colorDefault)
	c.log(colorize(colorGreen, "  -help -h      ")+"Display this help message.", colorDefault)
	c.log(colorize(colorGreen, "  --format      ")+"Convert to a specific format. Must be one of: vcard, vcard21,", colorDefault)
	c.log(colorize(colorGreen, "  --forgiving   ")+"Makes the parser less strict.", colorDefault)
	c.log("                vcard30, vcard40, icalendar20, jcal, jcard, json, mimedir.", colorDefault)
	c.log(colorize(colorGreen, "  --inputformat ")+"If the input format cannot be guessed from the extension, it", colorDefault)
	c.log("                must be specified here.", colorDefault)
	c.log(colorize(colorGreen, "  --pretty      ")+"json pretty-print.", colorDefault)
	c.log("", colorDefault)
}

func (c *CLI) showCommandsHelp() {
	c.log("Commands:", colorYellow)
	c.log(colorize(colorGreen, "  validate")+" source_file              Validates a file for correctness.", colorDefault)
	c.log(colorize(colorGreen, "  repair")+" source_file [output_file]  Repairs a file.", colorDefault)
	c.log(colorize(colorGreen, "  convert")+" source_file [output_file] Converts a file.", colorDefault)
	c.log(colorize(colorGreen, "  color")+" source_file                 Colorize a file, useful for debugging.", colorDefault)
}

func (c *CLI) showExamplesHelp() {
	c.log("Examples:", colorYellow)
	c.log("   vobject convert contact.vcf contact.json", colorDefault)
	c.log("   vobject convert --format=vcard40 old.vcf new.vcf", colorDefault)
	c.log("   vobject convert --inputformat=json --format=mimedir - -", colorDefault)
	c.log("   vobject color calendar.ics", colorDefault)
	c.log("", colorDefault)
	c.log("https://github.com/fruux/sabre-vobject", colorPurple)
}

const helpFooter = `
If source_file is set as '-', STDIN will be used.
If output_file is omitted, STDOUT will be used.
All other output is sent to STDERR.
`
