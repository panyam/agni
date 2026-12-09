package main

import (
	"github.com/panyam/goapplib/compress"

	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/service"
)

// copyStage makes the one compression stage the parts' copies and the answer cache's share, with
// workers workers, and names the encoder the parts use on it (agni issues 2258 and 2279). The answer
// cache writes "br" at server.AnswerQuality. Parts at that same level use it too, so a worker never
// swaps encoders. Parts at another level get an encoder of their own, which the answer cache never
// offers.
func copyStage(workers, level int) (*compress.Stage, string) {
	encoders := []compress.Encoder{server.AnswerEncoder()}
	encoding := encoders[0].Name
	if level != server.AnswerQuality {
		part := service.PartCopyEncoder(level)
		encoders, encoding = append(encoders, part), part.Name
	}
	return compress.NewStage(compress.StageOptions{Workers: workers, Encoders: encoders}), encoding
}
