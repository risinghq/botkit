package alerts

import (
	"context"
	"errors"
	"net/http"
	"net/mail"

	"github.com/risinghq/botkit/internal/rest"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

// byMail says that the service writes mails. Only such a service has a token.
func (w *Watch) byMail() bool { return w.Token != "" }

func (w *Watch) mailPage() []module.Section {
	return []module.Section{{
		Title: "Your mail",
		About: "The alerts say how many things failed, and never what people wrote.",
		Read:  w.readAddress,
		Actions: []module.Action{
			{Label: labelOn, Run: module.Submits(w.turnOnMail)},
			{Label: labelTest, Run: module.Submits(w.test)},
			{Label: labelOff, Confirm: "Stop the alerts?", Run: module.Submits(w.turnOff)},
		},
	}}
}

func (w *Watch) readAddress(ctx context.Context, _ module.Visit) (module.Content, error) {
	state, isOn, err := w.state(ctx)
	if err != nil {
		return module.Content{}, err
	}

	content := module.Content{Columns: []string{"Address"}, Empty: areOff}
	if !isOn {
		content.Hidden = []string{labelTest, labelOff}

		return content, nil
	}

	content.Hidden = []string{labelOn}
	content.Rows = []module.Row{{ID: state.Email, Cells: []any{state.Email}}}

	return content, nil
}

type mailbox struct {
	Email string `about:"Where the alerts go" label:"Your email"`
}

// turnOnMail sends a first mail, so an address that gets none is never turned on.
func (w *Watch) turnOnMail(ctx context.Context, visit module.Visit, _ string, asked mailbox) (string, error) {
	address, err := mail.ParseAddress(asked.Email)
	if err != nil {
		return "", messaging.Refuse("That is not an email address.")
	}

	err = w.start(ctx, visit.Now, address.Address)
	if err != nil {
		return "", err
	}

	return "The alerts are on. A first mail is on its way. If you do not see it, look in the spam folder.", nil
}

// refusal says in plain words why the service did not take a message.
func refusal(err error) error {
	status, isStatus := errors.AsType[*rest.StatusError](err)
	if isStatus && status.Code == http.StatusForbidden {
		return messaging.Refuse("The mail service may not write to this address. Whoever set it up can allow the address.")
	}

	return messaging.Refuse("The alert service did not take the message. Try again in a few minutes.")
}
