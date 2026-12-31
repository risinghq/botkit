package config_test

import (
	"errors"
	"testing"

	"github.com/risinghq/botkit/internal/config"
)

func TestTheTokenOfTheAlertServiceNeverGoesToThePublicServer(t *testing.T) {
	t.Parallel()

	const token = "the-token-of-the-alert-service"

	for _, service := range []string{"", "https://ntfy.sh/"} {
		env := fromMap(map[string]string{config.KeyAlertsToken: token, config.KeyAlertsURL: service})
		env.HTTP(false, true)

		if !errors.Is(env.Err(), config.ErrBadURL) {
			t.Errorf("service %q: Err() = %v, want ErrBadURL", service, env.Err())
		}
	}

	env := fromMap(map[string]string{config.KeyAlertsToken: token, config.KeyAlertsURL: "https://alerts.example.org"})
	if got := env.HTTP(false, true).AlertsToken; got != token || env.Err() != nil {
		t.Errorf("a service of one's own: token %q, Err() = %v", got, env.Err())
	}
}
