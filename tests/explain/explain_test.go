package explain_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/explain"
)

func TestEveryTopicReads(t *testing.T) {
	topics := explain.Topics()
	if len(topics) < 10 {
		t.Fatalf("only %d topics", len(topics))
	}
	for i, topic := range topics {
		if i > 0 && topics[i-1] >= topic {
			t.Fatal("topics not in order")
		}
		text, err := explain.Text(strings.ToUpper(topic))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(text, "\n") || strings.Contains(text, "  ") || len(text) < 200 {
			t.Fatalf("%s: %q", topic, text)
		}
	}
	if _, err := explain.Text("weather"); err == nil || !strings.Contains(err.Error(), "angels, capacity, contraction") {
		t.Fatalf("got %v", err)
	}
}

func TestWrap(t *testing.T) {
	text, _ := explain.Text("dip")
	out := explain.Wrap(text, 60)
	for _, line := range strings.Split(out, "\n") {
		if len(line) > 60 {
			t.Fatalf("line too long: %q", line)
		}
	}
	if strings.Join(strings.Fields(out), " ") != text {
		t.Fatal("wrapping lost words")
	}
	if explain.Wrap("", 10) != "" || explain.Wrap("averyveryverylongword", 5) != "averyveryverylongword" {
		t.Fatal("edges")
	}
}
