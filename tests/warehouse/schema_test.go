package warehouse_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

// lookup follows a dotted field path through the schema's properties and items.
func lookup(schema map[string]any, path string) bool {
	node := schema
	for _, part := range strings.Split(path, ".") {
		if items, ok := node["items"].(map[string]any); ok {
			node = items
		}
		props, ok := node["properties"].(map[string]any)
		if !ok {
			return false
		}
		next, ok := props[part].(map[string]any)
		if !ok {
			return false
		}
		node = next
	}
	return true
}

func TestSchemaCoversEveryField(t *testing.T) {
	fields := warehouse.Fields()
	if len(fields) < 20 {
		t.Fatalf("only %d fields: %v", len(fields), fields)
	}
	s := warehouse.Schema()
	for _, f := range fields {
		if !lookup(s, f) {
			t.Fatalf("the schema lacks %s", f)
		}
	}
	for _, want := range []string{"casks.gauges.wet", "casks.at.rick", "floors"} {
		found := false
		for _, f := range fields {
			found = found || f == want
		}
		if !found {
			t.Fatalf("fields lack %s", want)
		}
	}
}

func TestSchemaJSON(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(warehouse.SchemaJSON()), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["title"] != "crozeworks warehouse" || doc["additionalProperties"] != false {
		t.Fatalf("got %v", doc)
	}
}
