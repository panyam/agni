package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// operationsCmd is agni operations: the long-running work an agni server does on its designs, a
// preparation per write (agni issue 2318).
func operationsCmd() *cobra.Command {
	var remoteURL string
	cmd := &cobra.Command{
		Use:   "operations",
		Short: "List and wait on the work an agni server does on its designs, such as preparing a write",
		Long: `operations lists and waits on the work an agni serve does on its designs, such as preparing a
write (agni issue 2318). Each one is named operations/<id>.`,
		Example: `  agni operations list --remote http://localhost:8080
  agni operations list --design gateway --state failed --remote http://localhost:8080
  agni operations wait operations/1765370000000000000-abcdefgh --remote http://localhost:8080`,
	}
	cmd.PersistentFlags().StringVar(&remoteURL, "remote", "", "the agni serve whose operations to read, such as http://localhost:8080 (required)")
	client := func(cmd *cobra.Command) (webapiconnect.OperationServiceClient, error) {
		if remoteURL == "" {
			return nil, fmt.Errorf("agni operations needs --remote, the URL of an agni serve")
		}
		r, err := dialRemote(cmd.Context(), remoteURL)
		if err != nil {
			return nil, err
		}
		return webapiconnect.NewOperationServiceClient(r.http, r.url), nil
	}

	var design, state, format string
	list := &cobra.Command{
		Use:   "list",
		Short: "List the server's operations, newest first: each one's design, state, progress and error",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := client(cmd)
			if err != nil {
				return err
			}
			var filter string
			if design != "" {
				filter = fmt.Sprintf("design = %q", designName(design))
			}
			if state != "" {
				if filter != "" {
					filter += " AND "
				}
				filter += "state = " + state
			}
			resp := &webapi.ListOperationsResponse{}
			token := ""
			for {
				page, err := c.ListOperations(cmd.Context(), &webapi.ListOperationsRequest{Filter: filter, PageToken: token})
				if err != nil {
					return rpcFailed(err)
				}
				resp.Operations = append(resp.Operations, page.GetOperations()...)
				if token = page.GetNextPageToken(); token == "" {
					break
				}
			}
			w := cmd.OutOrStdout()
			if format == "json" {
				b, err := protojson.Marshal(resp)
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(w, string(b))
				return err
			}
			for _, op := range resp.GetOperations() {
				printOperation(w, op)
			}
			return nil
		},
	}
	list.Flags().StringVar(&design, "design", "", "only this design's, by its id or name")
	list.Flags().StringVar(&state, "state", "", "only those in this state: queued, running, done or failed")
	list.Flags().StringVar(&format, "format", "text", "text, or json for the ListOperationsResponse")

	wait := &cobra.Command{
		Use:   "wait <operation>",
		Short: "Wait until an operation is done or failed, and say which",
		Long: `wait waits until an operation is done or failed. While it runs, wait prints how many kinds of
parts it has made. It ends with the operation's line, and exits 1 when the operation failed.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd)
			if err != nil {
				return err
			}
			op, err := waitOperation(cmd.Context(), c, args[0], cmd.OutOrStdout())
			if err != nil {
				return err
			}
			printOperation(cmd.OutOrStdout(), op)
			if op.GetState() == webapi.OperationState_OPERATION_STATE_FAILED {
				return fmt.Errorf("%s failed", op.GetName())
			}
			return nil
		},
	}
	cmd.AddCommand(list, wait)
	return cmd
}

// waitOperation waits on the operation named until it is done or failed, a server's wait at a time,
// saying how far it has got each time it reads one that isn't.
func waitOperation(ctx context.Context, c webapiconnect.OperationServiceClient, name string, w io.Writer) (*webapi.Operation, error) {
	for {
		op, err := c.WaitOperation(ctx, &webapi.WaitOperationRequest{Name: name, TimeoutMs: int64(30 * time.Second / time.Millisecond)})
		if err != nil {
			return nil, rpcFailed(err)
		}
		switch op.GetState() {
		case webapi.OperationState_OPERATION_STATE_DONE, webapi.OperationState_OPERATION_STATE_FAILED:
			return op, nil
		}
		fmt.Fprintf(w, "%s %s, %d of %d kinds of parts made\n", op.GetDesign(), operationState(op), op.GetProducersDone(), op.GetProducers())
	}
}

// printOperation writes one operation as a line.
func printOperation(w io.Writer, op *webapi.Operation) {
	line := fmt.Sprintf("%s %s %s", op.GetName(), op.GetDesign(), operationState(op))
	if op.GetProducers() > 0 {
		line += fmt.Sprintf(", %d of %d kinds of parts made", op.GetProducersDone(), op.GetProducers())
	}
	if op.GetError() != "" {
		line += ": " + op.GetError()
	}
	fmt.Fprintln(w, line)
}

// operationState is an operation's state as a word.
func operationState(op *webapi.Operation) string {
	switch op.GetState() {
	case webapi.OperationState_OPERATION_STATE_QUEUED:
		return "queued"
	case webapi.OperationState_OPERATION_STATE_RUNNING:
		return "running"
	case webapi.OperationState_OPERATION_STATE_DONE:
		return "done"
	case webapi.OperationState_OPERATION_STATE_FAILED:
		return "failed"
	}
	return "unknown"
}
