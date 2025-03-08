package cli

import (
	"flag"
	"time"

	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

// oneFile reads options and returns the one warehouse file named among them.
func oneFile(fs *flag.FlagSet, args []string) (string, error) {
	files, err := manyFiles(fs, args)
	if err != nil {
		return "", err
	}
	if len(files) != 1 {
		return "", usagef("give one warehouse file, not %d", len(files))
	}
	return files[0], nil
}

// loadWarehouse reads a warehouse file and the units its results are written in.
func loadWarehouse(path, override string) (warehouse.File, units.System, error) {
	f, err := warehouse.Load(path)
	if err != nil {
		return f, units.System{}, err
	}
	sys, err := system(override, f.Units)
	return f, sys, err
}

// onFlag adds the --on option: the date a command works out the warehouse for.
func onFlag(fs *flag.FlagSet) *string {
	return fs.String("on", "", "the date to work for, written 2025-03-01 (today)")
}

// today is the date commands work for when not told; tests set it so their output keeps.
var today = func() time.Time {
	y, m, d := time.Now().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// onDate reads the --on option.
func onDate(text string) (time.Time, error) {
	if text == "" {
		return today(), nil
	}
	t, err := time.Parse(warehouse.DateLayout, text)
	if err != nil {
		return t, usagef("--on: %q is not a date written 2025-03-01", text)
	}
	return t, nil
}
