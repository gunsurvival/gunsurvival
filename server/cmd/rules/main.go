//go:build tinygo

// Command rules is package rules for the client: make rules builds it with TinyGo. Numbers
// go in and out through one shared array, in the order that client/src/game/rules.ts has.
package main

import "github.com/gunsurvival/gunsurvival/server/internal/rules"

const bufferSize = 1024

var (
	buffer [bufferSize]float64
	ground = rules.NewMap(0)
)

//go:wasmexport buffer
func shared() *float64 { return &buffer[0] }

// load makes the map and leaves its size and then its rocks in the buffer. It returns how
// many rocks there are.
//
//go:wasmexport load
func load(seed uint32) int32 {
	ground = rules.NewMap(seed)
	buffer[0] = ground.Size
	for i, r := range ground.Rocks {
		copy(buffer[1+3*i:], []float64{r.X, r.Y, r.Radius})
	}
	return int32(len(ground.Rocks))
}

// step moves the player in the buffer by the input behind it, and tells whether they fired.
//
//go:wasmexport step
func step() bool {
	p := rules.Player{
		X: buffer[0], Y: buffer[1], Aim: buffer[2],
		Health: int(buffer[3]), Ammo: int(buffer[4]), Wait: int(buffer[5]),
		Reloading: buffer[6] != 0, Protected: buffer[7] != 0,
	}
	in := buffer[8:]
	fired := p.Step(rules.Input{MoveX: in[0], MoveY: in[1], Aim: in[2], Shoot: in[3] != 0, Reload: in[4] != 0}, ground)
	copy(buffer[:], []float64{
		p.X, p.Y, p.Aim, float64(p.Health), float64(p.Ammo), float64(p.Wait), number(p.Reloading), number(p.Protected),
	})
	return fired
}

// flight leaves where a bullet is after every tick in the buffer, starting with 0. It
// returns how many places there are.
//
//go:wasmexport flight
func flight(x, y, angle float64) int32 {
	b := rules.NewBullet(x, y, angle)
	buffer[0], buffer[1] = b.X, b.Y
	n := 1
	for flying := true; flying; n++ {
		flying = b.Step(ground)
		buffer[2*n], buffer[2*n+1] = b.X, b.Y
	}
	return int32(n)
}

func number(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func main() {}
