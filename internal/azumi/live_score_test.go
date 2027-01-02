//go:build live

package azumi_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// scoresDir is in the build directory, which git ignores.
const scoresDir = "../../bin/eval"

// publish keeps the scores under the name AZUMI_EVAL_NAME, and writes a report
// that compares them with those of AZUMI_EVAL_AGAINST.
func (c *scorecard) publish(t *testing.T) {
	t.Helper()

	err := os.MkdirAll(scoresDir, 0o750)
	if err != nil {
		t.Fatal(err)
	}

	dir, err := os.OpenRoot(scoresDir)
	if err != nil {
		t.Fatal(err)
	}

	defer dir.Close() //nolint:errcheck // each file is already closed.

	var before scorecard

	if against := os.Getenv("AZUMI_EVAL_AGAINST"); against != "" {
		kept, err := dir.ReadFile(against + ".json")
		if err != nil {
			t.Fatal(err)
		}

		err = json.Unmarshal(kept, &before)
		if err != nil {
			t.Fatal(err)
		}
	}

	scores, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	name := os.Getenv("AZUMI_EVAL_NAME")

	files := map[string]string{name + ".json": string(scores), name + ".txt": c.report(&before), name + "-said.txt": c.transcript()}

	for file, text := range files {
		err = dir.WriteFile(file, []byte(text), 0o600)
		if err != nil {
			t.Fatal(err)
		}
	}
}

// report lists each trial with its score, the earlier score, and what went wrong.
func (c *scorecard) report(before *scorecard) string {
	var text strings.Builder

	fmt.Fprintf(&text, "%-22s %-8s %s\n", "trial", "right", "before")

	for _, name := range slices.Sorted(maps.Keys(c.Trials)) {
		one := c.Trials[name]
		fmt.Fprintf(&text, "%-22s %-8s %s\n", name, one, before.Trials[name])

		for _, miss := range one.Misses {
			fmt.Fprintf(&text, "    %s\n", miss)
		}
	}

	fmt.Fprintf(&text, "%-22s %-8s %s\n", "all", c.total(), before.total())
	fmt.Fprintf(&text, "%-22s $%-7s $%s\n", "cost", c.Cost, before.Cost)

	return text.String()
}

// transcript lists every answer under the name of its trial.
func (c *scorecard) transcript() string {
	var text strings.Builder

	for _, name := range slices.Sorted(maps.Keys(c.Trials)) {
		fmt.Fprintf(&text, "%s\n", name)

		for _, said := range c.Trials[name].Said {
			fmt.Fprintf(&text, "    %s\n", strings.Join(strings.Fields(said), " "))
		}
	}

	return text.String()
}

func (c *scorecard) total() *score {
	sum := &score{}
	for _, one := range c.Trials {
		sum.Runs += one.Runs
		sum.Right += one.Right
	}

	return sum
}

func (s *score) String() string {
	if s == nil || s.Runs == 0 {
		return "-"
	}

	return fmt.Sprintf("%d/%d", s.Right, s.Runs)
}
