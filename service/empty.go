package service

import "google.golang.org/protobuf/types/known/emptypb"

// emptied gives an RPC that answers google.protobuf.Empty its answer: the Empty on success, and the
// error alone on failure.
func emptied(err error) (*emptypb.Empty, error) {
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
