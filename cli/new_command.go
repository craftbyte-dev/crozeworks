package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/climate"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("new", command{
		summary: "a starting warehouse file with casks laid out in ricks, to fill in",
		usage: "crozeworks new [--name N] [--climate C] [--store S] [--casks N] [--type T] [--filled DATE] " +
			"[--strength S] [--per-tier N] [--out FILE]",
		run: runNew,
	})
	examples["new"] = "crozeworks new --name \"Warehouse 9\" --casks 12 --type hogshead --filled 2024-05-01"
}

type newCask struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Filled   string         `json:"filled"`
	Strength string         `json:"strength"`
	Fill     int            `json:"fill"`
	Seasons  string         `json:"seasons,omitempty"`
	At       map[string]any `json:"at"`
}

type newFile struct {
	Name    string    `json:"name"`
	Units   string    `json:"units"`
	Climate string    `json:"climate"`
	Store   string    `json:"store"`
	Floors  int       `json:"floors"`
	Casks   []newCask `json:"casks"`
}

func runNew(e env, args []string) error {
	fs := flags("new")
	name := fs.String("name", "Warehouse 1", "the warehouse's name")
	unitsName := fs.String("units", "si", "the units its reports are written in")
	climateName := fs.String("climate", "speyside", "its climate")
	storeName := fs.String("store", "dunnage", "its kind")
	count := fs.Int("casks", 6, "how many casks to lay out")
	typeName := fs.String("type", "hogshead", "their size")
	filledText := fs.String("filled", "", "the date they were filled (today)")
	strText := fs.String("strength", "63.5%", "the strength they were filled at")
	perTier := fs.Int("per-tier", 0, "casks along each tier before starting the next (the store's usual)")
	out := fs.String("out", "", "write the file here rather than to the output; an existing file is kept")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	if strings.TrimSpace(*name) == "" {
		return usagef("--name: the warehouse needs a name")
	}
	store, err := climate.StoreNamed(*storeName)
	if err != nil {
		return usagef("--store: %v", err)
	}
	if _, err := climate.Named(*climateName); err != nil {
		return usagef("--climate: %v", err)
	}
	entry, err := cask.Named(*typeName)
	if err != nil {
		return usagef("--type: %v", err)
	}
	if _, err := strength.Parse(*strText); err != nil {
		return usagef("--strength: %v", err)
	}
	filled := today()
	if *filledText != "" {
		if filled, err = time.Parse(warehouse.DateLayout, *filledText); err != nil {
			return usagef("--filled: %q is not a date written 2024-05-01", *filledText)
		}
	}
	if *count < 0 || *count > 5000 {
		return usagef("--casks: lay out 0 to 5000 casks")
	}
	along := *perTier
	if along == 0 {
		along = 12
	}
	if along < 1 {
		return usagef("--per-tier: at least one cask a tier")
	}
	high := map[string]int{"dunnage": 3, "racked": 12, "palletised": 6, "rickhouse": 3, "solera": 4}[store.Name]
	seasons := map[string]string{"barrel": "bourbon", "hogshead": "bourbon", "quarter": "bourbon", "butt": "sherry",
		"puncheon": "sherry", "octave": "sherry", "pipe": "port", "drum": "madeira", "barrique": "wine", "piece": "wine"}
	file := newFile{Name: *name, Units: *unitsName, Climate: *climateName, Store: store.Name, Floors: store.Floors}
	perRick := along * high
	for i := 0; i < *count; i++ {
		rick := i / perRick
		floor := rick % store.Floors
		in := i % perRick
		c := newCask{ID: fmt.Sprintf("%s-%04d", strings.ToUpper(entry.Name[:2]), i+1), Type: entry.Name,
			Filled: filled.Format(warehouse.DateLayout), Strength: *strText, Fill: 1,
			At: map[string]any{"floor": floor, "rick": string(rune('A' + rick%26)), "tier": in/along + 1,
				"position": in%along + 1}}
		if s, ok := seasons[entry.Name]; ok {
			c.Fill, c.Seasons = 2, s
		}
		file.Casks = append(file.Casks, c)
	}
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	// what is written must read back
	if _, err := warehouse.Parse(strings.NewReader(string(raw))); err != nil {
		return err
	}
	if *out == "" {
		_, err := e.stdout.Write(raw)
		return err
	}
	if _, err := os.Stat(*out); err == nil {
		return fmt.Errorf("%s already exists: it is left as it is", *out)
	}
	return writeFile(*out, string(raw))
}
