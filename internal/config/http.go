package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Environment keys of a bot that answers HTTP requests.
const (
	KeyHTTPAddr     = "BOTKIT_HTTP_ADDR"
	KeyHTTPURL      = "BOTKIT_HTTP_URL"
	KeyHTTPToken    = "BOTKIT_HTTP_TOKEN"    //nolint:gosec // the name of the setting, not a token.
	KeySitePassword = "BOTKIT_SITE_PASSWORD" //nolint:gosec // the name of the setting, not a password.
	KeyAlertsURL    = "BOTKIT_ALERTS_URL"
	KeyAlertsToken  = "BOTKIT_ALERTS_TOKEN" //nolint:gosec // the name of the setting, not a token.
	KeyAlertsHost   = "BOTKIT_ALERTS_HOST"
)

// defaultAlerts is the public server of ntfy.
const defaultAlerts = "https://ntfy.sh"

// MinSecret is the least characters of a token or a password nobody can guess.
const MinSecret = 16

var (
	// ErrWeakToken is returned by Env.Err for a short BOTKIT_HTTP_TOKEN or
	// BOTKIT_SITE_PASSWORD, and for a missing token.
	ErrWeakToken = errors.New("too short to be safe")
	// ErrBadURL is returned by Env.Err for a BOTKIT_HTTP_URL that is no web address.
	ErrBadURL = errors.New("not the address of a website")
)

// HTTP is where a bot listens for requests, and what lets them in.
type HTTP struct {
	// Addr is a host and port. Empty turns the listener off.
	Addr string
	// URL is where the web reaches Addr, without a slash at the end. It is empty when
	// the operator has not said.
	URL string
	// Token is what each request to a hook carries.
	Token string
	// Password opens the website. It is empty when the operator has not set one.
	Password string
	// Alerts is the ntfy server or the alert service of a bot with a website, without a
	// slash at the end.
	Alerts string
	// AlertsToken opens the alert service. It is empty for an ntfy server.
	AlertsToken string
	// AlertsHost names the computer to the alert service. It is empty when the operator
	// has not said.
	AlertsHost string
}

// HTTP reads the listener's settings, for a bot with hooks, a site or both. With
// an address, hooks need their token. The value of a secret stays out of the error.
func (e *Env) HTTP(hooks, site bool) HTTP {
	cfg := HTTP{Addr: e.String(KeyHTTPAddr, ""), URL: e.webAddress(KeyHTTPURL, "")}

	if hooks {
		cfg.Token = e.String(KeyHTTPToken, "")
		if cfg.Addr != "" {
			e.checkSecret(KeyHTTPToken, cfg.Token)
		}
	}

	if site {
		cfg.Alerts, cfg.AlertsToken = e.alerts()
		cfg.AlertsHost = e.String(KeyAlertsHost, "")

		cfg.Password = e.String(KeySitePassword, "")
		if cfg.Addr != "" && cfg.Password != "" {
			e.checkSecret(KeySitePassword, cfg.Password)
		}
	}

	return cfg
}

// alerts reads which service takes the alerts. The token must not reach the public
// server, so it needs the address of its service.
func (e *Env) alerts() (service, token string) {
	service, token = e.webAddress(KeyAlertsURL, defaultAlerts), e.String(KeyAlertsToken, "")
	if token != "" && service == defaultAlerts {
		e.errs = append(e.errs, fmt.Errorf("%s: %w: want the address of the alert service while %s is set",
			KeyAlertsURL, ErrBadURL, KeyAlertsToken))
	}

	return service, token
}

func (e *Env) checkSecret(key, value string) {
	if len(value) < MinSecret {
		e.errs = append(e.errs, fmt.Errorf("%s: %w: it needs %d characters or more while %s is set",
			key, ErrWeakToken, MinSecret, KeyHTTPAddr))
	}
}

func (e *Env) webAddress(key, def string) string {
	value := strings.TrimRight(e.String(key, def), "/")
	if value == "" {
		return ""
	}

	address, err := url.Parse(value)
	if err != nil || address.Host == "" || address.RawQuery != "" || address.Scheme != "https" && address.Scheme != "http" {
		e.errs = append(e.errs, fmt.Errorf("%s: %w: want one such as https://bot.example.org", key, ErrBadURL))
	}

	return value
}
