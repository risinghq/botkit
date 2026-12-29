package module

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module/internal/tables"
)

const (
	// keepNames is how long the names of a community are not asked for again.
	keepNames = 10 * time.Minute
	// askAgain is that time after the service did not answer.
	askAgain = 30 * time.Second
	// askTimeout bounds how long a page waits for the names of one community.
	askTimeout = 10 * time.Second
)

// Visit is the operator looking at the website. It turns the addresses that a
// module keeps into names.
type Visit struct {
	Transport messaging.Transport
	// Now is when the operator looks.
	Now time.Time
	// From is where a section that LooksBack starts.
	From time.Time

	directory *directory
}

// Chat names a chat or a community, such as "#general, Plaza".
func (v Visit) Chat(ctx context.Context, address messaging.Address) string {
	return v.directory.chat(ctx, v.Transport, address)
}

// Person names someone who has written to the bot.
func (v Visit) Person(ctx context.Context, address messaging.Address) string {
	return cmp.Or(v.directory.person(ctx, address), short(address))
}

// NamedPerson is someone who has written to the bot.
type NamedPerson struct {
	Address messaging.Address `json:"address"`
	Name    string            `json:"name"`
}

// People are all who have written to the bot, by name.
func (v Visit) People(ctx context.Context) ([]NamedPerson, error) {
	kept, err := v.directory.queries.People(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the people: %w", err)
	}

	people := make([]NamedPerson, 0, len(kept))
	for _, one := range kept {
		people = append(people, NamedPerson(one))
	}

	return people, nil
}

// NamedChat is a chat that the bot knows.
type NamedChat struct {
	Address messaging.Address `json:"address"`
	Name    string            `json:"name"`
}

// Chats are the group chats where the bot has been, by name.
func (v Visit) Chats(ctx context.Context) ([]NamedChat, error) {
	addresses, err := v.directory.queries.Chats(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the chats: %w", err)
	}

	chats := make([]NamedChat, 0, len(addresses))
	for _, address := range addresses {
		chats = append(chats, NamedChat{Address: address, Name: v.Chat(ctx, address)})
	}

	slices.SortFunc(chats, func(one, other NamedChat) int { return cmp.Compare(one.Name, other.Name) })

	return chats, nil
}

// directory keeps the names of the people who write to the bot, because no
// service can be asked for them later. It does so only in a bot with a website.
type directory struct {
	queries *tables.Queries
	keeps   bool

	mu          sync.Mutex
	people      map[messaging.Address]string
	communities map[messaging.Address]community
}

type community struct {
	name  string
	chats map[messaging.Address]string
	until time.Time
}

func newDirectory(queries *tables.Queries, keeps bool) *directory {
	return &directory{
		queries: queries, keeps: keeps,
		people: map[messaging.Address]string{}, communities: map[messaging.Address]community{},
	}
}

// meet keeps the name of who wrote msg.
func (d *directory) meet(ctx context.Context, msg messaging.Message) error {
	if !d.keeps || msg.PushName == "" || msg.User == "" {
		return nil
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if d.people[msg.User] == msg.PushName {
		return nil
	}

	err := d.queries.SetName(ctx, tables.SetNameParams{Address: msg.User, Name: msg.PushName})
	if err != nil {
		return fmt.Errorf("keep the name of someone: %w", err)
	}

	d.people[msg.User] = msg.PushName

	return nil
}

func (d *directory) person(ctx context.Context, address messaging.Address) string {
	name, err := d.queries.NameOf(ctx, address)
	if err != nil {
		return ""
	}

	return name
}

// chat falls back to the address, because a page is of use without names too.
func (d *directory) chat(ctx context.Context, transport messaging.Transport, address messaging.Address) string {
	whole, err := d.queries.CommunityOf(ctx, address)
	if err != nil {
		// A chat without a row is a direct one, or a community itself.
		if name := d.person(ctx, address); name != "" {
			return "Direct chat with " + name
		}

		whole = address
	}

	found := d.community(ctx, transport, whole)
	name := found.chats[address]

	switch {
	case name == "" || name == found.name:
		return cmp.Or(found.name, short(address))
	case found.name == "":
		return name
	default:
		return name + ", " + found.name
	}
}

func (d *directory) community(ctx context.Context, transport messaging.Transport, address messaging.Address) community {
	d.mu.Lock()
	defer d.mu.Unlock()

	known, found := d.communities[address]
	if found && time.Now().Before(known.until) {
		return known
	}

	// The names serve the next visit too, so the operator leaving the page does
	// not stop the question.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), askTimeout)
	defer cancel()

	err := known.ask(ctx, transport, address)

	known.until = time.Now().Add(keepNames)
	if err != nil {
		known.until = time.Now().Add(askAgain)
	}

	d.communities[address] = known

	return known
}

// ask leaves the names it had where the service does not answer.
func (c *community) ask(ctx context.Context, transport messaging.Transport, address messaging.Address) error {
	service, err := messaging.CommunityAt(transport, address)
	if err != nil {
		return fmt.Errorf("find the service of a chat: %w", err)
	}

	name, nameErr := service.CommunityName(ctx, address)
	if nameErr == nil {
		c.name = name
	}

	channels, ok := service.(messaging.Channels)
	if !ok {
		return nameErr //nolint:wrapcheck // only whether it failed matters.
	}

	chats, chatsErr := channels.ListChannels(ctx, address)
	if chatsErr != nil {
		return errors.Join(nameErr, chatsErr)
	}

	c.chats = make(map[messaging.Address]string, len(chats))
	for _, chat := range chats {
		c.chats[chat.Address] = chat.Name
	}

	return nameErr //nolint:wrapcheck // only whether it failed matters.
}

// short is what people know of an address: a number.
func short(address messaging.Address) string {
	number, _, _ := strings.Cut(string(address), "@")

	return number
}
