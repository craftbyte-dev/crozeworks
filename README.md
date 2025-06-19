# crozeworks

Cooperage and cask warehouse arithmetic, from the command line.

crozeworks gauges a cask from its measures or from a dip, plans the staves, head and hoops a
cooper raises it from, and follows the spirit inside it through the years: what the angels
take where it lies, what the oak gives, what it will hold when it is vatted, reduced and
bottled, and what duty it owes. A warehouse is kept as a JSON file of its casks, their fills,
places and gauges, and the warehouse commands read it to estimate the stock, find leaking
casks, map the floors and write a report.

It is a single Go program with no dependencies.

## Install

```
go install github.com/craftbyte-dev/crozeworks/cmd/crozeworks@latest
```

## Casks

A cask is named from the catalogue of standard sizes, or given by its inside measures, or by
its outside measures with the stave and head thicknesses.

```
$ crozeworks gauge --cask hogshead
hogshead: 836 mm long inside, 643 mm at the bilge, 566 mm at the heads
  holds 250.6 l as an arc
  mean diameter 617.8 mm, 0.673 of the way from head to bilge
  wetted surface 2.13 m2, 85.1 cm2 for each litre

  if it is    it holds
  spheroid    251.1 l
  arc         250.6 l   <
  spindle     250.6 l
  paraboloid  240.9 l
  cone        240.3 l
```

A dip at the bung gives the contents, and an alcoholometer reading taken away from 20 C is
corrected before the alcohol is counted.

```
$ crozeworks dip --cask hogshead --wet 410mm --apparent 62.4% --temperature 14C
hogshead on its side, wet dip 410 mm:
  holds 170.4 l, 68.0% full
  ullage 80.3 l of 250.6 l
  the reading corrects to 64.1% at 20 C (+1.7 points)
  at 64.1% that is 109.14 litres of pure alcohol, 57.66 proof gallons
```

Strength reads and writes on every scale, old British proof included.

```
$ crozeworks strength 11 o.p.
63.4% by volume
  126.9 us proof, 111.0 uk proof
  11.0 o.p. in the old British way
  55.5% by weight
  density 902.22 kg/m3 at 20.0 C
```

`design` works out a new cask; `staves`, `head` and `hoops` plan its wood and iron, `bill` a
whole run of them, and `oak` the logs they come from. `dipchart` prints or draws a dip chart,
and `table` a gauger's card. `climate`, `evaporate`, `mature`, `finish` and `solera` follow
spirit through the years where it lies.

## Vatting and bottling

Spirit is followed by the masses of ethanol and water in it, so the shrink of mixing is
counted wherever spirits meet.

```
$ crozeworks reduce --volume 639l --strength 60.7% --to 46% --bottle 70cl
639.0 l at 60.7% brought to 46.0%:
  add 211.0 l of water to make 843.2 l
  that is 6.78 l more water than the volumes differ by: the shrink of mixing
  fills 1204 bottles of 0.70 l with 0.40 l over

in 3 stages, resting the spirit between each:
  stage  from   to     add     makes
  1      60.7%  55.8%  58.5 l  695.1 l
  2      55.8%  50.9%  69.2 l  762.0 l
  3      50.9%  46.0%  83.3 l  843.2 l
```

## The warehouse

A warehouse file lists its casks with their size, fill date and strength, oak, place and
gauges. `crozeworks schema` prints its JSON Schema and `crozeworks new` lays one out to fill
in. The example Kilnbrae warehouse is in `examples/`.

```
$ crozeworks info --on 2025-03-01 examples/kilnbrae.json
Kilnbrae warehouse 3: a dunnage store of 3 floors in north east Scotland
  14 casks, filled with 3630.0 l holding 2316.2 litres of pure alcohol
  on 1 March 2025 the youngest is 1 year 1 month old and the oldest 15 years 3 months

  size      casks
  barrel    3
  barrique  1
  butt      2
  hogshead  4
  octave    1
  pipe      1
  quarter   2

  floor     casks
  0         5
  1         4
  2         4
  no place  1
```

`leaks` sets every span between gauges against the angels' share where the cask lies, and
exits 3 when it finds a cask losing more:

```
$ crozeworks leaks --on 2025-03-01 examples/kilnbrae.json
  cask     verdict  from        to          started  expected  gauged   beyond a year
  KB-0413  leaking  2014-11-20  2019-11-21  446.0 l  409.9 l   371.0 l  7.8 l

10 casks have no gauge to check
```

`list`, `cask`, `history`, `duty`, `pick`, `blend`, `bottle`, `sample`, `rotate`, `map`,
`capacity`, `forecast`, `stock`, `compare`, `lint` and `report` read the same file. Every command
that works for a date takes `--on`, and the warehouse commands exit 3 for a finding.

## What the figures rest on

`crozeworks explain` lists notes on each model: how casks are gauged, how the angels' share
and the oak are modelled and calibrated, and where the figures are judged rather than
measured.

## Exit codes

0 for a result in order, 1 when an input could not be read, 2 for a command line that could
not be run, and 3 when the command ran and found something to look at.

## Development

```
go test ./...
```

Tests live in `tests/`, one folder for each package, with fuzz targets for the readers. The
CI runs every command over the examples.
