package server

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"connectrpc.com/connect"

	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/service"
)

// Every rpc of DesignViewService reaches the service. The adapter embeds the generated
// Unimplemented handler, so an rpc without its own adapter method compiles and answers
// "unimplemented" at run time, as MeasureNetLengths first did (agni issue 2028). Each method is
// called with an empty request on an adapter over an empty service. A delegating method returns the
// service's answer or error, or panics on what the empty service lacks. Only the stub answers
// "<method> is not implemented".
func TestEveryDesignViewRPCHasAnAdapter(t *testing.T) {
	a := reflect.ValueOf(NewDesignView(&service.DesignViewService{}))
	iface := reflect.TypeOf((*webapiconnect.DesignViewServiceHandler)(nil)).Elem()
	called := 0
	for i := 0; i < iface.NumMethod(); i++ {
		name := iface.Method(i).Name
		fn := a.MethodByName(name)
		if fn.Type().NumIn() != 2 || fn.Type().In(1).Kind() != reflect.Pointer {
			continue // a streaming rpc takes a stream, not a request
		}
		req := reflect.New(fn.Type().In(1).Elem())
		msg := req.Elem().FieldByName("Msg")
		msg.Set(reflect.New(msg.Type().Elem()))
		called++
		func() {
			defer func() { _ = recover() }()
			err, _ := fn.Call([]reflect.Value{reflect.ValueOf(context.Background()), req})[1].Interface().(error)
			var ce *connect.Error
			if errors.As(err, &ce) && ce.Code() == connect.CodeUnimplemented && strings.HasSuffix(ce.Message(), " is not implemented") {
				t.Errorf("%s answers %q: add its adapter method to DesignView", name, ce.Message())
			}
		}()
	}
	if called != iface.NumMethod() || called < 16 {
		t.Errorf("called %d of %d rpcs, want every one of at least 16", called, iface.NumMethod())
	}
}
