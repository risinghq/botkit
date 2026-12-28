package module

import (
	"fmt"
	"time"

	"github.com/risinghq/botkit/internal/config"
)

// ErrNoValue is wrapped by the error for a required setting that is unset.
var ErrNoValue = config.ErrNoValue

// Setting describes a setting to the operator, who can then also change it on the
// website. See Env.Offer.
type Setting = config.Setting

// Env reads the settings that the operator gives a module, in environment variables or
// on the website. An empty one counts as unset. A bad value in the environment reads as
// the default, and the bot then refuses to start with an error that names every bad
// one, so a New function has nothing to check. A bad one of the website also reads as
// the default, and the website says what is wrong with it.
type Env struct {
	settings *config.Env
}

// NewEnv reads from lookup, which has the signature of os.LookupEnv.
func NewEnv(lookup func(key string) (string, bool)) *Env {
	return EnvOf(config.New(lookup))
}

// EnvOf reads through settings, which botkit itself reads from too.
func EnvOf(settings *config.Env) *Env { return &Env{settings: settings} }

// Offer puts settings on the website, under the title of their group. Call it before
// they are read. A setting that is not offered, such as the path of a file, can only be
// set where the bot is installed.
func (e *Env) Offer(group string, settings ...Setting) { e.settings.Offer(group, settings...) }

// String reads text. A setting without a default takes "" and is optional.
func (e *Env) String(key, def string) string { return e.settings.String(key, def) }

// Required reads text that the module cannot work without, such as an API key. It is
// empty in a bot that waits for the operator to set it on the website. Such a bot
// builds its modules, to show their pages, but does not connect.
func (e *Env) Required(key string) string { return e.settings.Required(key) }

// Int reads a whole number no smaller than minimum.
func (e *Env) Int(key string, def, minimum int) int { return e.settings.Int(key, def, minimum) }

// Duration reads a time such as "90s" or "5m", no shorter than minimum.
func (e *Env) Duration(key string, def, minimum time.Duration) time.Duration {
	return e.settings.Duration(key, def, minimum)
}

// Bool reads true or false.
func (e *Env) Bool(key string, def bool) bool { return e.settings.Bool(key, def) }

func (e *Env) err() error {
	err := e.settings.Err()
	if err != nil {
		return fmt.Errorf("configuration: %w", err)
	}

	return nil
}
