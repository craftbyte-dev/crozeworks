// Command crozeworks gauges casks, plans the staves and hoops that make them and follows
// the spirit inside them through the warehouse.
package main

import (
	"os"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
