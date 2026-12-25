package summarizer

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/taigrr/crunch/internal/db"
)

func TestBuildPromptProjectAndStableTimestampOrder(t *testing.T) {
	date := time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC)
	messages := []db.UserMessage{
		{Project: "zebra", Timestamp: date.Add(10 * time.Hour), Text: "zebra first tie"},
		{Project: "alpha", Timestamp: date.Add(12 * time.Hour), Text: "alpha later"},
		{Project: "zebra", Timestamp: date.Add(9 * time.Hour), Text: "zebra early"},
		{Project: "alpha", Timestamp: date.Add(8 * time.Hour), Text: "alpha early"},
		{Project: "zebra", Timestamp: date.Add(10 * time.Hour), Text: "zebra second tie"},
	}
	original := append([]db.UserMessage(nil), messages...)

	prompt := BuildPrompt(messages, date)
	wantOrder := []string{
		"## Project: alpha\n\n",
		"[08:00] alpha early\n\n",
		"[12:00] alpha later\n\n",
		"## Project: zebra\n\n",
		"[09:00] zebra early\n\n",
		"[10:00] zebra first tie\n\n",
		"[10:00] zebra second tie\n\n",
	}
	previous := -1
	for _, fragment := range wantOrder {
		position := strings.Index(prompt, fragment)
		if position <= previous {
			t.Fatalf("missing or out-of-order fragment %q in prompt:\n%s", fragment, prompt)
		}
		if strings.Count(prompt, fragment) != 1 {
			t.Fatalf("fragment %q must appear exactly once", fragment)
		}
		previous = position
	}
	if !reflect.DeepEqual(messages, original) {
		t.Fatalf("BuildPrompt mutated caller messages: got %#v, want %#v", messages, original)
	}
	for range 20 {
		if got := BuildPrompt(messages, date); got != prompt {
			t.Fatal("identical messages produced different prompts")
		}
	}
}

func TestBuildPromptEmptyMessages(t *testing.T) {
	date := time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC)
	for _, messages := range [][]db.UserMessage{nil, {}} {
		prompt := BuildPrompt(messages, date)
		if !strings.Contains(prompt, "Friday, December 25, 2026") {
			t.Fatal("empty prompt input lost the target date")
		}
		if strings.Contains(prompt, "## Project:") {
			t.Fatal("empty input produced a phantom project")
		}
		if prompt != BuildPrompt(nil, date) {
			t.Fatal("nil and empty input produced different prompts")
		}
	}
}
