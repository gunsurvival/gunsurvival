// Package protocol translates between bytes and the game's own types. Nothing else
// on the server knows the wire format.
//
// Rare messages that must arrive are Protocol Buffers (proto/). The two that fly
// many times per second, snapshots and inputs, are packed by the bit; the client's
// half is in client/src/net, and testdata/ holds both to the same bytes.
package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
)

func EncodeWelcome(id game.PlayerID) ([]byte, error) {
	data, err := proto.Marshal(&pb.ServerMessage{Payload: &pb.ServerMessage_Welcome{
		Welcome: &pb.Welcome{
			PlayerId: uint32(id), TickRate: game.TickRate,
			WorldWidth: game.Width, WorldHeight: game.Height,
			PlayerSpeed: game.PlayerSpeed, PlayerRadius: game.PlayerRadius,
		},
	}})
	if err != nil {
		return nil, fmt.Errorf("encode welcome: %w", err)
	}
	return data, nil
}
