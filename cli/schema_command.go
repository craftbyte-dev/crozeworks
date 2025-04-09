package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("schema", command{
		summary: "the JSON Schema of a warehouse file, for an editor to check files against",
		usage:   "crozeworks schema [--out FILE]",
		run:     runSchema,
	})
	examples["schema"] = "crozeworks schema --out warehouse.schema.json"
}

func runSchema(e env, args []string) error {
	fs := flags("schema")
	out := fs.String("out", "", "write the schema to this file")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	if *out != "" {
		return writeFile(*out, warehouse.SchemaJSON())
	}
	fmt.Fprint(e.stdout, warehouse.SchemaJSON())
	return nil
}
