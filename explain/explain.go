// Package explain holds short notes on the models behind the commands, so a cooper or a
// warehouse keeper can see what a figure rests on before trusting it.
package explain

import (
	"fmt"
	"sort"
	"strings"
)

var topics = map[string]string{
	"gauging": `A cask is gauged by its inside length and its diameters at the bilge and the heads.
How the staves curve between them is judged, and the old gaugers sorted casks into four
varieties, from the middle of a spheroid, the fullest, through the parabolic spindle and two
frustums of a paraboloid to two frustums of a cone, the flattest. A fifth here is a circular
arc, the curve a stave of even stiffness takes. The spheroid's volume is also Kepler's barrel
rule.`,
	"dip": `A lying cask is dipped through the bung. The spirit lies level, so each slice along the
cask holds a segment of its circle, and since the slices narrow towards the heads the same
level fills less of each further from the bung. The contents are the segments summed along
the cask; a standing cask fills slice by slice up its axis.`,
	"strength": `Strength is the volume of alcohol in a hundred volumes of spirit at 20 C. US proof
is twice that. British proof spirit, fixed by Sikes in 1816, was 57.15 percent, the weakest
that would still let soaked gunpowder burn. A hydrometer floated in warm spirit sinks further
and reads strong, so readings are corrected by the densities of ethanol and water at the
temperature read.`,
	"contraction": `Ethanol and water shrink when mixed: half and half lose about 3.6 percent of
their volume. So spirit is followed by the masses of ethanol and water in it, which are
conserved, and a vatting or a reduction holds less than its parts, and water added to
reduce spirit is more than the volumes differ by.`,
	"angels": `Water and alcohol leave a cask through the staves as vapour. Alcohol always leaves,
at its vapour pressure in the spirit, taken from Van Laar's activities. Water leaves in
proportion to how dry the air is. In a damp Scottish warehouse the strength falls; at the top
of a Kentucky rickhouse in summer it rises. The rates are set so new make in a barrel in a
dunnage store at 9.5 C loses two percent a year and 0.4 of a point. A new cask's dry oak also
soaks up a few litres in its first months.`,
	"oak": `What the oak gives comes out at a rate that doubles every ten degrees, faster from
small casks with more oak to each litre, and levels off as the wood is spent. Stronger spirit
takes more of the vanilla and colour, weaker more of the tannin and sugars. A refill keeps
about half its first fill's activity, and gives up what it held before in its first years.
The indices are against what a new raw American barrel gives in full, and are judged, not
measured.`,
	"staves": `Staves are jointed so their edges point at the axis, and every stave narrows from
bilge to head in the same proportion as the cask. Mixed widths are set up until one more would
close the ring and the last is cut to fit, unless it would be a sliver. Bending stretches the
outer face by half the thickness over the radius it is bent to; under 0.8 percent bends easily
over the fire.`,
	"hoops": `A hoop is made a little smaller than where it is to sit and driven down the slope of
the staves until it grips. Its two edges sit on different diameters, so the iron is flared.
Near the bilge the staves barely slope, so taking up a millimetre there takes a long drive,
and a dried out cask may need more than its bilge hoops can give.`,
	"solera": `A solera's rows are drawn a share at each saca, the bottom row for bottling, each
made up from the row above and the top from new wine. No butt is ever emptied. With no losses,
each row adds the time between sacas over the share drawn to the age of what passes through
it; the losses to the air make the rows above draw a little more and the wine younger.`,
	"duty": `Duty is charged on the alcohol, not the liquid: on litres of pure alcohol in Britain
and the European Union, on proof gallons in the United States, where the first quantity a
producer releases in a year is charged less. Spirit in bond owes its duty when it leaves.`,
	"rotation": `A cask's maturing is counted as equivalent years at 15 C: the oak's warmth summed day by
day on the floor it lay on, twice as fast for every ten degrees. Casks of the same year's fill
that have drifted apart are paired, the furthest matured with the least, to swap floors.`,
	"finishing": `A finishing cask takes a spirit after its first and gives on top of what the first
gave: its own oak at its own rate, and most of what it held before, which comes out of the
surface fast. What the first cask cleaned stays clean; the second cleans a share of the rest.`,
	"stock": `A stock book takes each cask's estimate at the start and the end of a period, adds the
casks filled and takes off the samples drawn. What is left to balance it is the loss to the air,
and to any cask leaking besides, so a regauge that finds a cask short shows in the losses.`,
	"labels": `A spirit's label may state its strength three tenths of a point off the truth. Fills are
judged by the average system: a batch must hold the declared volume on average, no more than
one bottle in forty may be short by more than the tolerable negative error for its size, and
none by twice it.`,
	"yield": `A stave log is cut into bolts of stave length, and blanks are laid out round each ring of
heartwood between the core and the sapwood. Sawing loses a kerf and the knotty; splitting loses
no kerf but far more to splits that wander and twist, which is why split oak costs so much more
of the tree.`,
	"design": `A cask's volume grows with the cube of its size at the same proportions, so a cask of a
standard's shape for any volume has the standard's measures times the cube root of the ratio
of their volumes. To fit a space, the largest cask of the shape touches its length or height.`,
	"logger": `A logger's record of time, temperature and humidity is averaged month by month into a
climate year, which then stands for the built in climates everywhere. Every month must have
readings; a record of more than a year averages the same month of each year together.`,
	"capacity": `A warehouse's racking is so many ricks on each floor, so many tiers in each rick and
places along each tier, no higher than its kind of store stacks. A cask with no place is offered
the lowest free one, the ground floor and the bottom tier first, where it is easiest to reach
and coolest; casks filled first are placed first.`,
	"sampling": `A sample drawn to nose a cask leaves it for good. A gauge already counts the samples
drawn before it, so an estimate takes off only those drawn since its last gauge, and a cask is
due a sample when it has gone unsampled, or unopened since its fill, for longer than asked.`,
	"leaks": `Each span between gauges is set against what the angels' share should have taken
where the cask lies. A cask losing two litres a year more than that and half again the
expected loss is called leaking; one holding two litres a year more than it should is called
suspect, which is usually a gauging slip.`,
}

// Topics lists the topics in order.
func Topics() []string {
	out := make([]string, 0, len(topics))
	for t := range topics {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// Text is a topic's note as one paragraph.
func Text(topic string) (string, error) {
	t, ok := topics[strings.ToLower(strings.TrimSpace(topic))]
	if !ok {
		return "", fmt.Errorf("no topic %q (%s)", topic, strings.Join(Topics(), ", "))
	}
	return strings.Join(strings.Fields(t), " "), nil
}

// Wrap breaks a paragraph into lines no wider than width, only between words.
func Wrap(text string, width int) string {
	var lines []string
	line := ""
	for _, w := range strings.Fields(text) {
		if line != "" && len(line)+1+len(w) > width {
			lines = append(lines, line)
			line = w
		} else if line == "" {
			line = w
		} else {
			line += " " + w
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
