package warehouse

import (
	"encoding/json"
	"reflect"
	"strings"
)

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

func integer(desc string, min int) map[string]any {
	return map[string]any{"type": "integer", "minimum": min, "description": desc}
}

// Schema is a JSON Schema for warehouse files, so editors can check them as they are
// written.
func Schema() map[string]any {
	quantity := func(desc, example string) map[string]any {
		s := str(desc)
		s["pattern"] = `^\s*[-+]?(\d+(\.\d*)?|\.\d+)([eE][-+]?\d+)?\s*\S`
		s["examples"] = []string{example}
		return s
	}
	date := str("a date, written 2014-03-12")
	date["pattern"] = `^\d{4}-\d{2}-\d{2}$`
	at := map[string]any{
		"type": "object", "additionalProperties": false, "required": []string{"rick", "tier", "position"},
		"description": "where the cask lies",
		"properties": map[string]any{
			"floor":    integer("the floor, the ground floor being 0", 0),
			"rick":     str("the rick, a row of racks or a run of dunnage"),
			"tier":     integer("the tier up from the floor", 1),
			"position": integer("the place along the tier", 1),
		},
	}
	gauge := map[string]any{
		"type": "object", "additionalProperties": false, "required": []string{"date"},
		"properties": map[string]any{
			"date":     date,
			"volume":   quantity("the contents, with a unit", "231 l"),
			"wet":      quantity("a wet dip at the bung instead of a volume", "520 mm"),
			"strength": quantity("the true strength at 20 C", "61.9%"),
		},
	}
	caskSchema := map[string]any{
		"type": "object", "additionalProperties": false, "required": []string{"id", "type", "filled", "strength"},
		"properties": map[string]any{
			"id":       str("the cask's number"),
			"type":     str("a standard size: firkin, kilderkin, octave, quarter, barrel, barrique, piece, hogshead, puncheon, butt, pipe or drum"),
			"filled":   date,
			"strength": quantity("the strength filled at", "63.5%"),
			"volume":   quantity("the volume filled; the cask less one percent if not given", "245 l"),
			"oak":      str("the oak; the size's usual if not given"),
			"finish":   str("the toast or char, such as medium plus or char 3"),
			"fill":     integer("1 for a new cask, 2 for its first refill and so on", 1),
			"seasons":  str("what the cask held before: bourbon, sherry, wine, port, rum, madeira or cognac"),
			"spirit":   str("what the cask holds"),
			"at":       at,
			"gauges":   map[string]any{"type": "array", "items": gauge},
			"moves": map[string]any{"type": "array", "items": map[string]any{
				"type": "object", "additionalProperties": false, "required": []string{"date", "from"},
				"description": "a move: where the cask lay before the date",
				"properties":  map[string]any{"date": date, "from": at},
			}},
			"samples": map[string]any{"type": "array", "items": map[string]any{
				"type": "object", "additionalProperties": false, "required": []string{"date", "volume"},
				"properties": map[string]any{
					"date":   date,
					"volume": quantity("the spirit drawn, with a unit", "0.2 l"),
				},
			}},
		},
	}
	return map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"title":                "crozeworks warehouse",
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"name"},
		"properties": map[string]any{
			"name":    str("the warehouse's name"),
			"units":   map[string]any{"enum": []string{"si", "us", "imperial"}, "description": "the units reports are written in"},
			"climate": str("the climate: speyside, islay, kentucky, tennessee, cognac, jerez, barbados, taiwan or tasmania"),
			"store":   map[string]any{"enum": []string{"dunnage", "racked", "palletised", "rickhouse", "solera"}},
			"floors":  integer("how many floors; the store's usual if not given", 1),
			"casks":   map[string]any{"type": "array", "items": caskSchema},
		},
	}
}

// SchemaJSON is the schema written out.
func SchemaJSON() string {
	raw, _ := json.MarshalIndent(Schema(), "", "  ")
	return string(raw) + "\n"
}

// Fields lists every JSON field the reader accepts, as dotted paths, so the schema can be
// held to them.
func Fields() []string {
	var out []string
	var walk func(t reflect.Type, prefix string)
	walk = func(t reflect.Type, prefix string) {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct {
			return
		}
		for i := 0; i < t.NumField(); i++ {
			tag := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
			if tag == "" {
				continue
			}
			out = append(out, prefix+tag)
			walk(t.Field(i).Type, prefix+tag+".")
		}
	}
	walk(reflect.TypeOf(rawFile{}), "")
	return out
}
