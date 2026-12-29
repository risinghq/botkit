package azumi

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/internal/azumi/internal/tables"
	"github.com/risinghq/botkit/internal/record"
	"github.com/risinghq/botkit/messaging"
)

const (
	pruneAnswersEvery = time.Hour

	// slowAnswer and longAnswer, in characters, are what the review marks.
	slowAnswer = 20 * time.Second
	longAnswer = 400

	reviewClock = "Jan 2 15:04:05"
	indent      = "\n     "
)

// review keeps what people asked and what the model answered, for the operator.
type review struct {
	store   reviewStore
	version string
	model   string
	log     *slog.Logger
}

// keep saves reply. An answer goes out also when this fails.
func (r review) keep(ctx context.Context, msg messaging.Message, reply ai.Reply, failure error, took time.Duration) {
	saving, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveTimeout)
	defer cancel()

	one := &given{
		chat: msg.Chat, message: msg.ID, version: r.version, model: r.model, exchange: reply.Exchange,
		took: took, cost: reply.Usage.Cost, searches: reply.Usage.Searches,
	}
	if failure != nil {
		one.failure = failure.Error()
	}

	err := r.store.add(saving, one)
	if err != nil {
		r.log.ErrorContext(ctx, "could not keep an answer for review", "error", err)
	}
}

func (r review) prune(ctx context.Context, _ messaging.Transport, now time.Time) error {
	return r.store.deleteBefore(ctx, now.Add(-record.Keep))
}

// reviewSubcommand prints the answers of the last hours.
func reviewSubcommand() messaging.Subcommand {
	return messaging.Subcommand{
		Name:  "answers",
		Usage: record.PeriodUsage,
		Check: func(args []string) error {
			_, err := record.Period(args)

			return err
		},
		Run: func(ctx context.Context, operator messaging.Operator, args []string) error {
			length, err := record.Period(args)
			if err != nil {
				return err
			}

			return printAnswers(ctx, operator.Database, operator.Out, time.Now().Add(-length))
		},
	}
}

func printAnswers(ctx context.Context, database *sql.DB, out io.Writer, from time.Time) error {
	stored := tables.NewStore(database)

	err := stored.Create(ctx)
	if err != nil {
		return err
	}

	answers, err := reviewStore{tables: stored}.since(ctx, from)
	if err != nil {
		return err
	}

	var (
		text   strings.Builder
		marked int
	)

	for index := range answers {
		one := &answers[index]
		if len(one.marks()) > 0 {
			marked++
		}

		text.WriteString("\n" + one.String() + "\n")
	}

	_, err = fmt.Fprintf(out, "%d answers since %s, %d of them marked with !\n%s",
		len(answers), from.Format(reviewClock+" MST"), marked, text.String())

	return err
}

// marks say why the operator should look at an answer.
func (g *given) marks() []string {
	var marks []string

	if g.failure != "" {
		marks = append(marks, "failed: "+g.failure)
	}

	for _, made := range g.exchange.Used {
		if made.Refused {
			marks = append(marks, "refused by "+made.Tool+": "+made.Result)
		}
	}

	if g.took >= slowAnswer {
		marks = append(marks, "slow")
	}

	if length := len([]rune(g.exchange.Answer)); length > longAnswer {
		marks = append(marks, fmt.Sprintf("long: %d characters", length))
	}

	return marks
}

func (g *given) String() string {
	asked := g.exchange.Question
	lines := []string{fmt.Sprintf("%s  %s in %s  %.1fs  $%s  searches %d  %s  build %s  message %s",
		asked.At.Format(reviewClock), asked.From, g.chat, g.took.Seconds(), g.cost, g.searches, g.model, g.version, g.message)}

	add := func(label, text string) {
		lines = append(lines, "  "+label+"  "+strings.ReplaceAll(text, "\n", indent))
	}

	for _, mark := range g.marks() {
		add("!", mark)
	}

	add("Q", asked.Text)

	for _, step := range g.steps() {
		add("+", step)
	}

	add("A", g.exchange.Answer)

	return strings.Join(lines, "\n")
}

// steps are what the model used before it answered.
func (g *given) steps() []string {
	return each(g.exchange.Used, func(made *ai.Use) string {
		if made.Searched != "" {
			return "searched the web: " + made.Searched
		}

		return made.Tool + " " + string(made.Input)
	})
}
