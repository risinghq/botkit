// Package settings keeps what the operator sets on the website.
package settings

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"

	"github.com/risinghq/botkit/internal/settings/internal/tables"
	"github.com/risinghq/botkit/internal/vault"
	"github.com/risinghq/botkit/module"
)

//go:embed internal/tables/schema.sql
var schema string

// Store keeps the settings in the database of the bot, the secret ones sealed.
type Store struct {
	database *sql.DB
	vault    *vault.Vault
}

// Change gives a setting another value. An empty one takes it back to its default.
type Change struct {
	Key, Value string
	Secret     bool
}

// Open makes the table when it is not there yet.
func Open(ctx context.Context, database *sql.DB, safe *vault.Vault) (*Store, error) {
	_, err := database.ExecContext(ctx, schema)
	if err != nil {
		return nil, fmt.Errorf("create the table of the settings: %w", err)
	}

	return &Store{database: database, vault: safe}, nil
}

// All returns the saved values by key. It leaves out a secret that was sealed with
// another password, so that the bot asks for it again.
func (s *Store) All(ctx context.Context) (map[string]string, error) {
	rows, err := tables.New(s.database).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the settings: %w", err)
	}

	values := make(map[string]string, len(rows))

	for _, row := range rows {
		value, err := s.open(row)
		if err != nil {
			return nil, fmt.Errorf("open the setting %s: %w", row.Key, err)
		}

		if value != "" {
			values[row.Key] = value
		}
	}

	return values, nil
}

// Save keeps all changes, or none when it fails.
func (s *Store) Save(ctx context.Context, changes []Change) error {
	rows := make([]tables.SaveParams, 0, len(changes))

	for _, change := range changes {
		row := tables.SaveParams{Key: change.Key, Value: change.Value}

		if change.Secret && change.Value != "" {
			sealed, err := s.vault.Seal(useOf(change.Key), change.Value)
			if err != nil {
				return fmt.Errorf("seal the setting %s: %w", change.Key, err)
			}

			row.Value, row.IsSealed = sealed, true
		}

		rows = append(rows, row)
	}

	err := module.Together(ctx, s.database, func(change *sql.Tx) error { return write(ctx, tables.New(change), rows) })
	if err != nil {
		return fmt.Errorf("save the settings: %w", err)
	}

	return nil
}

func (s *Store) open(row tables.SiteSetting) (string, error) {
	if !row.IsSealed {
		return row.Value, nil
	}

	value, err := s.vault.Open(useOf(row.Key), row.Value)
	if errors.Is(err, vault.ErrSealed) {
		return "", nil
	}

	return value, err //nolint:wrapcheck // All names the setting.
}

func write(ctx context.Context, queries *tables.Queries, rows []tables.SaveParams) error {
	for _, row := range rows {
		var err error

		if row.Value == "" {
			err = queries.Remove(ctx, row.Key)
		} else {
			err = queries.Save(ctx, row)
		}

		if err != nil {
			return fmt.Errorf("%s: %w", row.Key, err)
		}
	}

	return nil
}

// useOf is what the vault seals the setting for.
func useOf(key string) string { return "setting " + key }
