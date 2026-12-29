//go:build live

package azumi //nolint:testpackage // Shows the store to the tests, like export_test.go.

import (
	"context"
	"database/sql"
	"time"

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/internal/azumi/internal/tables"
)

// Used is what an answer took.
type Used struct {
	// Tools are the names of the tools, and "web" for a search that the model ran.
	Tools   []string
	Cost    ai.Dollars
	Failure string
}

// ReadAnswers lists what each answer in database took, oldest first.
func ReadAnswers(ctx context.Context, database *sql.DB) ([]Used, error) {
	answers, err := reviewStore{tables: tables.NewStore(database)}.since(ctx, time.Time{})
	if err != nil {
		return nil, err
	}

	all := make([]Used, 0, len(answers))

	for index := range answers {
		one := Used{Cost: answers[index].cost, Failure: answers[index].failure}

		for _, made := range answers[index].exchange.Used {
			if made.Searched != "" {
				one.Tools = append(one.Tools, "web")
			} else {
				one.Tools = append(one.Tools, made.Tool)
			}
		}

		all = append(all, one)
	}

	return all, nil
}
