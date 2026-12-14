package report

import (
	"fmt"
	"strings"
)

// DatasheetsNote is the sentence saying a run read no datasheet facts from the services its config
// named and its host could not open, or "" when it left none out (agni issue 2536). A server serves
// no folder a client names, and the browser engine holds none, so a project's file:// folder is left
// out there. The CLI says so on stderr, and the report says it again for a reader who opens it later.
func DatasheetsNote(leftOut []string) string {
	if len(leftOut) == 0 {
		return ""
	}
	noun := "service"
	if len(leftOut) > 1 {
		noun = "services"
	}
	return fmt.Sprintf("This run read no datasheet facts from %s, the datasheet %s its config named, since the host that ran it can't serve them. Publish them to a datasheet service and name its URL.", strings.Join(leftOut, ", "), noun)
}
