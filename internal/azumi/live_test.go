//go:build live

package azumi_test

import (
	"database/sql"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/internal/azumi"
)

// usualRuns is how often each trial runs. The model answers differently each
// time, so one run says little.
const usualRuns = 3

// heard is the last answer of a trial, and what the whole trial used.
type heard struct {
	botkittest.Answer

	tools   []string
	failure string
	cost    ai.Dollars
}

// TestLiveAnswers asks the real model what the trials say, and writes how often
// each answer was right. It fails only when an answer breaks a check that must
// always hold.
func TestLiveAnswers(t *testing.T) {
	t.Parallel()

	key := os.Getenv("AZUMI_API_KEY")
	if key == "" {
		t.Fatal("AZUMI_API_KEY is empty")
	}

	runs := runsOfEach(t)
	card := &scorecard{Trials: make(map[string]*score)}

	t.Cleanup(func() { card.publish(t) })

	for _, one := range trials() {
		for run := range runs {
			t.Run(fmt.Sprintf("%s/%d", one.name, run+1), func(t *testing.T) {
				t.Parallel()

				got := one.play(t, key)
				broken := one.judge(got)
				card.add(one.name, got, broken)

				for _, check := range broken {
					if check.must {
						t.Errorf("%s: it said %q", check.name, got.Text())
					}
				}
			})
		}
	}
}

// runsOfEach is AZUMI_EVAL_RUNS, or the usual number.
func runsOfEach(t *testing.T) int {
	t.Helper()

	chosen := os.Getenv("AZUMI_EVAL_RUNS")
	if chosen == "" {
		return usualRuns
	}

	runs, err := strconv.Atoi(chosen)
	if err != nil {
		t.Fatalf("AZUMI_EVAL_RUNS: %v", err)
	}

	return runs
}

// play sends the lines of the trial in a new group.
func (o trial) play(t *testing.T, key string) heard {
	t.Helper()

	var database *sql.DB

	options := []botkittest.Option{
		botkittest.Setting("AZUMI_API_KEY", key),
		botkittest.Setting("AZUMI_TIME_ZONE", "America/Lima"),
		botkittest.Setting("AZUMI_PER_MINUTE_GROUP", "0"),
		botkittest.Setting("BOTKIT_SITE_PASSWORD", "a-password-of-the-test"),
		unlimited(),
		listens(t),
	}
	if model := os.Getenv("AZUMI_MODEL"); model != "" {
		options = append(options, botkittest.Setting("AZUMI_MODEL", model))
	}

	room := botkittest.NewGroup(t, azumi.ReviewedBot(&database), options...)

	if o.tone != "" {
		setTone(t, room, o.tone)
	}

	var got heard

	for _, send := range o.lines {
		got.Answer = send(t, room)
	}

	used, err := azumi.ReadAnswers(t.Context(), database)
	if err != nil {
		t.Fatal(err)
	}

	for _, answer := range used {
		got.cost += answer.Cost
		got.tools = append(got.tools, answer.Tools...)
		got.failure += answer.Failure
	}

	return got
}

// judge returns the checks that got breaks.
func (o trial) judge(got heard) []check {
	return slices.DeleteFunc(slices.Concat(always(), o.checks), func(one check) bool { return one.holds(got) })
}

// scorecard adds up the trials, which run side by side.
type scorecard struct {
	mu sync.Mutex

	Trials map[string]*score `json:"trials"`
	Cost   ai.Dollars        `json:"micros"`
}

type score struct {
	Runs   int      `json:"runs"`
	Right  int      `json:"right"`
	Misses []string `json:"misses"`
	// Said is every answer. Checks cannot hear whether an answer is warm, so a
	// person reads them.
	Said []string `json:"said"`
}

func (c *scorecard) add(name string, got heard, broken []check) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.Trials[name] == nil {
		c.Trials[name] = &score{}
	}

	one := c.Trials[name]
	one.Runs++
	one.Said = append(one.Said, got.Text())
	c.Cost += got.cost

	if len(broken) == 0 {
		one.Right++

		return
	}

	names := make([]string, 0, len(broken))
	for _, check := range broken {
		names = append(names, check.name)
	}

	one.Misses = append(one.Misses, fmt.Sprintf("%s: %q, tools %v %s", strings.Join(names, ", "), got.Text(), got.tools, got.failure))
}
