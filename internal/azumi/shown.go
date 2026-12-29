package azumi

import (
	"maps"
	"sync"
	"time"

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/messaging"
)

// showAgainFor is how long people keep asking about a picture. The model reads it
// again with each question, which costs tokens.
const showAgainFor = 30 * time.Minute

// shown holds the last question with a picture of each chat. It is only in memory,
// so that no picture of a person is saved.
type shown struct {
	mu   sync.Mutex
	last map[messaging.Address]ai.Question
}

func newShown() *shown { return &shown{last: make(map[messaging.Address]ai.Question)} }

// keep holds asked, if it has a picture, and lets go of what is too old.
func (s *shown) keep(chat messaging.Address, asked ai.Question) {
	s.mu.Lock()
	defer s.mu.Unlock()

	maps.DeleteFunc(s.last, func(_ messaging.Address, one ai.Question) bool { return isOldPicture(one, asked.At) })

	if asked.Picture.Data != nil {
		s.last[chat] = asked
	}
}

func (s *shown) forget(chat messaging.Address) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.last, chat)
}

// restore puts the picture back in the conversation of chat, which is saved without
// it. A question that is no longer in the conversation stays out.
func (s *shown) restore(chat messaging.Address, past []ai.Exchange, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	asked, isKept := s.last[chat]
	if !isKept || isOldPicture(asked, now) {
		return
	}

	saved := asked.WithoutPicture()

	for index := range past {
		one := &past[index].Question
		if one.At.Unix() == saved.At.Unix() && one.From == saved.From && one.Text == saved.Text {
			*one = asked
		}
	}
}

func isOldPicture(asked ai.Question, now time.Time) bool { return now.Sub(asked.At) > showAgainFor }
