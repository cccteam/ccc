// Package persona is the cast of the persona sign-in of an application's test
// environments: the shape of the file the application declares its personas in, and the
// reader that checks it.
//
// A test environment (a pull-request environment, or the first environment itself) seeds
// a cast of personas: accounts with names, addresses and roles that exercise the
// application's screens, which nobody can sign in as through a real identity provider. The
// persona provider signs a person in as one of them after that person has signed in to the
// provider's host as themselves and the host has said they may enter the application; the
// application takes the sign-in through the session library's generic OpenID Connect
// method, whose subject is the persona's login.
//
// The application declares its cast in cast.json beside its auth package, which the auth
// package embeds, and seeds the cast's accounts at start where the persona method is
// registered (the auth's SeedCast). Registering the cast with the provider is the work of
// the pipeline that deploys the application and no part of this package. Lodestar reads
// its cast through this package (pkg/auth/crew).
package persona

import (
	"bytes"
	"encoding/json"
	"regexp"

	"github.com/go-playground/errors/v5"
)

// Persona is one member of the cast: a seeded account a person may sign in as.
type Persona struct {
	// Login is the persona's sign-in name: the username of the account the application
	// seeds, and the subject of the identity the provider asserts. Lowercase letters,
	// digits, dots, hyphens and underscores, starting with a letter.
	Login string `json:"login"`
	// Name is the persona's display name, which the picker shows; the login when empty.
	Name string `json:"name,omitempty"`
	// Email is the persona's address, which the seeded account carries; none when empty.
	Email string `json:"email,omitempty"`
	// Roles are the roles the seeded account holds, by name as the auth's role file
	// defines them: a global role is held in the global partition, a domain role in
	// every tenant domain. The picker shows them beside the persona.
	Roles []string `json:"roles,omitempty"`
}

// Cast is the cast file's content.
type Cast struct {
	Personas []Persona `json:"personas"`
}

// loginRE is the shape of a login.
var loginRE = regexp.MustCompile(`^[a-z][a-z0-9._-]*$`)

// maxLogin bounds a login's length.
const maxLogin = 64

// ReadCast reads a cast file and checks it: at least one persona, each with a well-formed
// login no other persona has.
func ReadCast(data []byte) (*Cast, error) {
	var cast Cast
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cast); err != nil {
		return nil, errors.Wrap(err, "json.Decoder.Decode()")
	}
	if len(cast.Personas) == 0 {
		return nil, errors.New("the cast names no persona: list the personas the test environments seed under \"personas\"")
	}
	seen := make(map[string]bool, len(cast.Personas))
	for i := range cast.Personas {
		p := &cast.Personas[i]
		switch {
		case p.Login == "" || len(p.Login) > maxLogin || !loginRE.MatchString(p.Login):
			return nil, errors.Newf("persona %d: the login %q is not lowercase letters, digits, dots, hyphens and underscores starting with a letter, at most %d long", i+1, p.Login, maxLogin)
		case seen[p.Login]:
			return nil, errors.Newf("the login %q names two personas: each persona has its own", p.Login)
		}
		seen[p.Login] = true
		if p.Name == "" {
			p.Name = p.Login
		}
	}

	return &cast, nil
}
