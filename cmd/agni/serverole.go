package main

import "fmt"

// The roles --role names (agni issue 2331).
const (
	roleBoth   = "both"
	roleIngest = "ingest"
	roleServe  = "serve"
)

// checkRole refuses a --role the server can't run as. ingest and serve split one server over
// shared stores, so each needs --store and, with --parts, --answers-store. A serve process
// takes no writes, so the flags that start them, follows, ingests, bootstraps and webhooks, belong
// to ingest.
func checkRole(role string, store, answers, parts, writes bool) error {
	switch role {
	case roleBoth:
		return nil
	case roleIngest, roleServe:
	default:
		return fmt.Errorf("--role %q: want ingest, serve or both", role)
	}
	if !store {
		return fmt.Errorf("--role %s shares its stores with the other role's processes, so it needs --store", role)
	}
	if parts && !answers {
		return fmt.Errorf("--role %s shares its parts with the other role's processes, so it needs --answers-store", role)
	}
	if role == roleServe && writes {
		return fmt.Errorf("--role serve takes no writes, so --ingest-mount, --poll, --bootstrap and the webhook secrets belong on the ingest role")
	}
	return nil
}
