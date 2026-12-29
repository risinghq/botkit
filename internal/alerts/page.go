package alerts

import (
	"context"
	"fmt"
	"time"

	"rsc.io/qr"

	"github.com/risinghq/botkit/internal/alerts/internal/tables"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const areOff = "The alerts are off. Press Turn on."

// The buttons of the page.
const (
	labelOn   = "Turn on"
	labelTest = "Send a test"
	labelOff  = "Turn off"
)

// Module is a module.New with the page of the alerts. The operator turns them on
// there, so it has no switch.
func (w *Watch) Module(context.Context, module.Host) (module.Module, error) {
	page := w.phonePage()
	if w.byMail() {
		page = w.mailPage()
	}

	return module.Module{
		Name: "alerts", Fixed: true,
		About:  "Tells you when the bot is down, loses its connection or fails.",
		Glance: w.glance,
		Page:   page,
	}, nil
}

func (w *Watch) phonePage() []module.Section {
	return []module.Section{
		{
			Title: "Your phone",
			About: "The alerts go through ntfy, a free app. They say how many things failed, and never what people wrote.",
			Read:  w.readSteps,
			Actions: []module.Action{
				{Label: labelOn, Run: module.Submits(w.turnOn)},
				{Label: labelTest, Run: module.Submits(w.test)},
				{
					Label: labelOff, Confirm: "Stop the alerts? To turn them on again you must set up the phone again.",
					Run: module.Submits(w.turnOff),
				},
			},
		},
		{
			Title: "Code for an Android phone",
			About: "Scan it with the camera once the app is installed. It adds the bot to the app.",
			Read:  w.readCode, Picture: w.code,
		},
	}
}

func (w *Watch) glance(ctx context.Context, _ module.Visit) ([]module.Figure, error) {
	_, isOn, err := w.state(ctx)
	if err != nil {
		return nil, err
	}

	value := "off"
	if isOn {
		value = "on"
	}

	return []module.Figure{{Label: "Alerts", Value: value}}, nil
}

func (w *Watch) readSteps(ctx context.Context, _ module.Visit) (module.Content, error) {
	state, isOn, err := w.state(ctx)
	if err != nil {
		return module.Content{}, err
	}

	content := module.Content{Columns: []string{"Step", "What to do on your phone"}, Empty: areOff}
	if !isOn {
		content.Hidden = []string{labelTest, labelOff}

		return content, nil
	}

	content.Hidden = []string{labelOn}

	for index, step := range []string{
		"Install the app ntfy from Play Store or App Store.",
		"In the app, press + and type this name: " + state.Topic,
		"Press Send a test here. The phone should show it within a minute.",
	} {
		content.Rows = append(content.Rows, module.Row{ID: state.Topic, Cells: []any{index + 1, step}})
	}

	return content, nil
}

func (w *Watch) readCode(ctx context.Context, _ module.Visit) (module.Content, error) {
	state, isOn, err := w.state(ctx)
	if err != nil || !isOn {
		return module.Content{Empty: areOff}, err
	}

	return module.Content{Columns: []string{"Name"}, Rows: []module.Row{{ID: state.Topic, Cells: []any{state.Topic}}}}, nil
}

func (w *Watch) code(_ context.Context, topic string) (messaging.Image, error) {
	drawn, err := qr.Encode(w.service.link(topic), qr.M)
	if err != nil {
		return messaging.Image{}, fmt.Errorf("draw the code: %w", err)
	}

	return messaging.Image{Data: drawn.PNG(), MIME: "image/png"}, nil
}

func (w *Watch) turnOn(ctx context.Context, visit module.Visit, _ string, _ struct{}) (string, error) {
	err := w.start(ctx, visit.Now, "")
	if err != nil {
		return "", err
	}

	return "The alerts are on. Now follow the steps on your phone.", nil
}

// start turns the alerts on. An email gets a first alert, and must be able to.
func (w *Watch) start(ctx context.Context, now time.Time, email string) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	_, isOn, err := w.state(ctx)
	if err != nil {
		return err
	}

	if isOn {
		return messaging.Refuse("The alerts are on already.")
	}

	state := tables.Alert{Topic: newTopic(w.Bot), Email: email, ToldUntil: now.UnixMilli()}

	if email != "" {
		err = w.sayHello(ctx, &state)
		if err != nil {
			return err
		}
	}

	err = w.queries.Start(ctx, tables.StartParams{Topic: state.Topic, Email: state.Email, ToldUntil: state.ToldUntil})
	if err != nil {
		return fmt.Errorf("turn on the alerts: %w", err)
	}

	return nil
}

func (w *Watch) sayHello(ctx context.Context, state *tables.Alert) error {
	err := w.send(ctx, state, alert{
		Title: "says hello", Priority: priorityNormal, Click: pageOverview, Message: "This is a test. The alerts reach you.",
	})
	if err != nil {
		w.Log.WarnContext(ctx, "could not send a test alert", "error", err)

		return refusal(err)
	}

	return nil
}

func (w *Watch) test(ctx context.Context, _ module.Visit, _ string, _ struct{}) (string, error) {
	state, isOn, err := w.state(ctx)
	if err != nil {
		return "", err
	}

	if !isOn {
		return "", messaging.Refuse(areOff)
	}

	err = w.sayHello(ctx, &state)
	if err != nil {
		return "", err
	}

	if w.byMail() {
		return "Sent. If you do not see the mail in a few minutes, look in the spam folder.", nil
	}

	return "Sent. If the phone stays silent, compare the name in the app with the one here.", nil
}

func (w *Watch) turnOff(ctx context.Context, _ module.Visit, _ string, _ struct{}) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	state, isOn, err := w.state(ctx)
	if err != nil {
		return "", err
	}

	if !isOn {
		return "", messaging.Refuse("The alerts are off already.")
	}

	// Without this, the operator would hear that the bot is down.
	err = w.service.cancel(ctx, state.Topic)
	if err != nil {
		w.Log.WarnContext(ctx, "could not turn off the alerts", "error", err)

		return "", messaging.Refuse("The alert service did not answer. Try again in a few minutes.")
	}

	err = w.queries.Stop(ctx)
	if err != nil {
		return "", fmt.Errorf("turn off the alerts: %w", err)
	}

	return "The alerts are off.", nil
}
