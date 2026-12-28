// Package protocol translates between the messages in proto/ and the game's own
// types. Nothing else on the server knows the wire format.
package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
)

// MaxClientMessageBytes is far more than any ClientMessage needs.
const MaxClientMessageBytes = 1024

// DecodeInput reads a ClientMessage. ok is false when it holds a kind of message
// this server does not know, which a newer client may send.
func DecodeInput(data []byte) (in game.Input, ok bool, err error) {
	var msg pb.ClientMessage
	if err := proto.Unmarshal(data, &msg); err != nil {
		return game.Input{}, false, fmt.Errorf("decode client message: %w", err)
	}
	input := msg.GetInput()
	if input == nil {
		return game.Input{}, false, nil
	}
	return game.Input{
		Seq:   input.Seq,
		MoveX: float64(input.MoveX), MoveY: float64(input.MoveY), Aim: float64(input.Aim),
	}, true, nil
}

func EncodeWelcome(id game.PlayerID) ([]byte, error) {
	return encode(&pb.ServerMessage{Payload: &pb.ServerMessage_Welcome{
		Welcome: &pb.Welcome{
			PlayerId: uint32(id), TickRate: game.TickRate,
			WorldWidth: game.Width, WorldHeight: game.Height,
			PlayerSpeed: game.PlayerSpeed, PlayerRadius: game.PlayerRadius,
		},
	}})
}

func EncodeSnapshot(w *game.World) ([]byte, error) {
	players := make([]*pb.Player, 0, len(w.Players()))
	for _, p := range w.Players() {
		players = append(players, &pb.Player{
			Id: uint32(p.ID), X: float32(p.X), Y: float32(p.Y), Aim: float32(p.Aim), InputSeq: p.InputSeq,
		})
	}
	return encode(&pb.ServerMessage{Payload: &pb.ServerMessage_Snapshot{
		Snapshot: &pb.Snapshot{Tick: w.Tick(), Players: players},
	}})
}

func encode(msg *pb.ServerMessage) ([]byte, error) {
	data, err := proto.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("encode server message: %w", err)
	}
	return data, nil
}
