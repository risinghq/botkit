package messaging

import "context"

// Linking is the account that the operator wants the bot to use.
type Linking struct {
	// Service is the Account.Service it belongs to.
	Service string
	// Phone is its number, "+" and digits, for a code to type on that phone.
	// Empty asks for a code to scan with it.
	Phone string
}

// LinkStep is what the operator has to do next on the phone of the account. At
// most one of its fields is set.
type LinkStep struct {
	// Scan is the content of a QR code. A new one replaces it every few seconds.
	Scan string
	// Type is a code to type.
	Type string
	// Accepted is set once the phone has accepted the bot, which still has to log
	// in.
	Accepted bool
}

// Linker is an optional Transport interface for a service where the bot uses the
// account of a person, who lets it in from their phone.
type Linker interface {
	// Link gives the bot an account on a service whose Account is Linkable. It
	// calls show with each step, and returns once the account is stored, or with a
	// *RefusalError in the chain when the operator can do something about it. The
	// Transport itself does not start to use the account: open another one.
	Link(ctx context.Context, account Linking, show func(LinkStep) error) error
}
