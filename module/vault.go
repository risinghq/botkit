package module

import "github.com/risinghq/botkit/internal/vault"

// Vault encrypts the keys that a module keeps in the database, such as one that the
// operator types on the website. A copy of the database alone does not give them away.
type Vault = vault.Vault

// ErrSealed is returned by Vault.Open for what it cannot read: the operator set another
// password since, or somebody changed it.
var ErrSealed = vault.ErrSealed
