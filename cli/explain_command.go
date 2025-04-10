package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/explain"
)

func init() {
	register("explain", command{
		summary: "what a model rests on: gauging, dips, strength, the angels' share, the oak and more",
		usage:   "crozeworks explain [TOPIC | --list]",
		run:     runExplain,
	})
	examples["explain"] = "crozeworks explain angels"
}

func runExplain(e env, args []string) error {
	fs := flags("explain")
	list := fs.Bool("list", false, "list the topics")
	width := fs.Int("width", 88, "wrap the text to this width")
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if *list || len(words) == 0 {
		for _, t := range explain.Topics() {
			fmt.Fprintln(e.stdout, t)
		}
		return nil
	}
	if len(words) > 1 {
		return usagef("give one topic")
	}
	if *width < 20 {
		return usagef("--width: at least 20")
	}
	text, err := explain.Text(words[0])
	if err != nil {
		return usagef("%v", err)
	}
	fmt.Fprintln(e.stdout, explain.Wrap(text, *width))
	return nil
}
