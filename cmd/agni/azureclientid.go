package main

import (
	"fmt"
	"os"
)

// useAzureClientID sets AZURE_CLIENT_ID to id for the Azure credentials the server makes, which
// read it to pick a user-assigned managed identity. AKS workload identity sets the variable from
// the ServiceAccount, and a different id here is refused, since one of the two names the wrong
// identity.
func useAzureClientID(id string) error {
	if id == "" {
		return nil
	}
	if have := os.Getenv("AZURE_CLIENT_ID"); have != "" && have != id {
		return fmt.Errorf("--azure-client-id %s: AZURE_CLIENT_ID is already %s; drop one, since they name different identities", id, have)
	}
	return os.Setenv("AZURE_CLIENT_ID", id)
}
