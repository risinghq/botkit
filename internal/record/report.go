package record

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/risinghq/botkit/internal/record/internal/tables"
	"github.com/risinghq/botkit/messaging"
)

const (
	// PeriodUsage is the usage of a subcommand that takes a Period.
	PeriodUsage   = "[PERIOD, such as 6h]"
	defaultPeriod = 6 * time.Hour

	// slowAnswer and longOffline are what the report warns about.
	slowAnswer  = 20 * time.Second
	longOffline = time.Minute

	mostLost    = 10
	columnGap   = 2
	longVersion = 12

	clockLayout = "Jan 2 15:04:05"

	median = 0.5
	nearly = 0.95
)

// Report is the subcommand that tells the operator what the bot did lately.
func Report() messaging.Subcommand {
	return messaging.Subcommand{
		Name:  "report",
		Usage: PeriodUsage,
		Check: func(args []string) error {
			_, err := Period(args)

			return err
		},
		Run: func(ctx context.Context, operator messaging.Operator, args []string) error {
			length, err := Period(args)
			if err != nil {
				return err
			}

			now := time.Now()

			return report(ctx, operator.Database, operator.Out, now.Add(-length), now)
		},
	}
}

// Period reads how far back a subcommand looks. Its error wraps ErrUsage.
func Period(args []string) (time.Duration, error) {
	switch len(args) {
	case 0:
		return defaultPeriod, nil
	case 1:
		length, err := time.ParseDuration(args[0])
		if err != nil || length <= 0 || length > Keep {
			return 0, fmt.Errorf("%w: %q is no period up to %v", messaging.ErrUsage, args[0], Keep)
		}

		return length, nil
	default:
		return 0, messaging.ErrUsage
	}
}

func report(ctx context.Context, database *sql.DB, out io.Writer, from, now time.Time) error {
	err := createTables(ctx, database)
	if err != nil {
		return err
	}

	queries := tables.New(database)

	first, err := queries.First(ctx)
	if err != nil {
		return fmt.Errorf("read the start of the record: %w", err)
	}

	if first == 0 {
		_, err = fmt.Fprintln(out, "The record is empty. It begins when the bot starts.")

		return err //nolint:wrapcheck // the output is the operator's terminal.
	}

	begins := time.UnixMilli(first)
	isCut := begins.After(from)

	if isCut {
		from = begins
	}

	entries, before, err := read(ctx, queries, from)
	if err != nil {
		return err
	}

	found := summarize(entries, before, from, now)

	page := &page{Writer: tabwriter.NewWriter(out, 0, 0, columnGap, ' ', 0)}
	page.write(&found, isCut)

	return errors.Join(page.err, page.Flush())
}

// read returns the entries since from, and the last event about the connection
// before it.
func read(ctx context.Context, queries *tables.Queries, from time.Time) (entries []entry, before string, err error) {
	rows, err := queries.Since(ctx, from.UnixMilli())
	if err != nil {
		return nil, "", fmt.Errorf("read the record: %w", err)
	}

	earlier, err := queries.Before(ctx, from.UnixMilli())
	if err != nil {
		return nil, "", fmt.Errorf("read the record: %w", err)
	}

	if len(earlier) > 0 {
		before = earlier[0]
	}

	entries = make([]entry, len(rows))

	for index := range rows {
		row := &rows[index]
		entries[index] = entry{at: time.UnixMilli(row.At), version: row.Version, level: row.Level, name: row.Name, message: row.Message}

		err = json.Unmarshal([]byte(row.Attrs), &entries[index].attrs)
		if err != nil {
			return nil, "", fmt.Errorf("read entry %d of the record: %w", row.ID, err)
		}
	}

	return entries, before, nil
}

// page writes the report and keeps the first error.
type page struct {
	*tabwriter.Writer

	err error
}

func (p *page) linef(format string, values ...any) {
	_, err := fmt.Fprintf(p, format+"\n", values...)
	if p.err == nil {
		p.err = err
	}
}

func (p *page) write(found *summary, isCut bool) {
	p.linef("From %s to %s", found.from.Format(clockLayout), found.to.Format(clockLayout+" MST"))

	if isCut {
		p.linef("The record begins only then.")
	}

	p.findings(found)
	p.messages(found)
	p.versions(found.versions)
	p.problems(found.problems)
}

func (p *page) findings(found *summary) {
	p.linef("\nNEEDS A LOOK")

	needs := findings(found)
	for _, need := range needs {
		p.linef("- %s", need)
	}

	if len(needs) == 0 {
		p.linef("Nothing.")
	}
}

// findings are what the operator should look into, worst first.
func findings(found *summary) []string {
	var needs []string

	when := func(is bool, format string, values ...any) {
		if is {
			needs = append(needs, fmt.Sprintf(format, values...))
		}
	}

	errorCount := 0

	for _, trouble := range found.problems {
		if trouble.level == levelError {
			errorCount += trouble.count
		}
	}

	slow := found.total.percentile(nearly)

	when(!found.isOnline, "The bot is not connected now.")
	when(found.crashes > 0, "Runs that ended without a clean stop: %d.", found.crashes)
	when(len(found.lost) > 0, "Messages the bot took and never finished: %d.", len(found.lost))
	when(found.total.failed > 0, "Messages whose answer failed: %d of %d.", found.total.failed, found.total.accepted)
	when(errorCount > 0, "Errors in the log: %d.", errorCount)
	when(found.offline >= longOffline, "Time without a connection: %v.", found.offline.Round(time.Second))
	when(slow >= slowAnswer, "One message in 20 took %s or longer.", seconds(slow))

	return needs
}

func (p *page) messages(found *summary) {
	total := &found.total

	p.linef("\nMESSAGES")
	p.linef("taken\t%d", total.accepted)
	p.linef("finished\t%d", total.done)
	p.linef("failed\t%d", total.failed)
	p.linef("in progress\t%d", found.working)
	p.linef("never finished\t%d", len(found.lost))

	for _, lost := range found.lost[:min(len(found.lost), mostLost)] {
		p.linef("  %s\t%s", lost.at.Format(clockLayout), lost.message)
	}

	for _, reason := range slices.Sorted(maps.Keys(found.unanswered)) {
		p.linef("left unanswered: %s\t%d", reason, found.unanswered[reason])
	}

	p.linef("time to finish\tmedian %s, 95%% within %s, slowest %s",
		seconds(total.percentile(median)), seconds(total.percentile(nearly)), seconds(total.percentile(1)))

	p.linef("\nMODEL")
	p.linef("calls\t%d", total.asked)
	p.linef("calls that failed\t%d", total.noAnswer)
	p.linef("cost\t$%.4f", total.dollars)
	p.linef("paid searches\t%d", total.searches)

	p.linef("\nCONNECTION")
	p.linef("starts\t%d", found.starts)
	p.linef("time offline\t%v", found.offline.Round(time.Second))
}

func (p *page) versions(versions []*tally) {
	if len(versions) == 0 {
		return
	}

	p.linef("\nBUILDS")
	p.linef("build\ttaken\tfinished\tfailed\tmedian\t95%%\tcalls\tcost of a call")

	for _, build := range versions {
		p.linef("%s\t%d\t%d\t%d\t%s\t%s\t%d\t$%.5f", build.version[:min(len(build.version), longVersion)],
			build.accepted, build.done, build.failed, seconds(build.percentile(median)), seconds(build.percentile(nearly)),
			build.asked, build.dollars/float64(max(build.asked, 1)))
	}
}

func (p *page) problems(problems []*problem) {
	if len(problems) == 0 {
		return
	}

	p.linef("\nWARNINGS AND ERRORS")
	p.linef("level\ttimes\tlast\twhat")

	for _, trouble := range problems {
		what := trouble.name
		if trouble.detail != "" {
			what += ": " + strings.ReplaceAll(trouble.detail, "\n", "; ")
		}

		p.linef("%s\t%d\t%s\t%s", trouble.level, trouble.count, trouble.last.Format(clockLayout), what)
	}
}

func seconds(d time.Duration) string { return fmt.Sprintf("%.1fs", d.Seconds()) }
