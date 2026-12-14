package main

import (
	"fmt"
	"os"
	"testing"

	"github.com/panyam/agni/internal/datasheets/agnidstest"
)

// TestMain runs the agni CLI in place of the tests when AGNI_TEST_RUN_CLI is set, so a test can
// start agni serve as a process of its own from the test binary, as trial --profile --roles does
// (agni issue 2265).
func TestMain(m *testing.M) {
	if os.Getenv("AGNI_TEST_RUN_CLI") == "1" {
		cmd := rootCmd()
		cmd.SetArgs(os.Args[1:])
		if err := cmd.Execute(); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	// A project naming datasheets: [file://./params] starts agnids, built here from this checkout
	// (agni issue 2523). A child of a test that runs the CLI inherits $AGNI_AGNIDS.
	cleanup, err := agnidstest.Setenv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	closeDatasheets()
	cleanup()
	os.Exit(code)
}
