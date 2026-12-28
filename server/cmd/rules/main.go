//go:build tinygo

// Command rules is package rules for the client: make rules builds it with TinyGo. Numbers
// go in and out through one shared array, in the order that client/src/game/rules.ts has.
//
// The garbage collector is off: only load may allocate.
package main

import "github.com/gunsurvival/gunsurvival/server/internal/rules"

const (
	bufferSize = 1024
	// Hands has this many numbers, after x and y.
	playerSize = 22
)

var (
	buffer [bufferSize]float64
	ground = rules.NewMap(0)
	crates [64]rules.Place
	tuning = rules.NewTuning()
)

//go:wasmexport buffer
func shared() *float64 { return &buffer[0] }

// load makes the map and leaves in the buffer: its size, how many rocks and bushes there
// are, and then the place and radius of each.
//
//go:wasmexport load
func load(seed uint32) {
	ground = rules.NewMap(seed)
	tuning = rules.NewTuning()
	buffer[0], buffer[1], buffer[2] = ground.Size, float64(len(ground.Rocks)), float64(len(ground.Bushes))
	at := 3
	for _, circles := range [][]rules.Circle{ground.Rocks, ground.Bushes} {
		for _, c := range circles {
			buffer[at], buffer[at+1], buffer[at+2] = c.X, c.Y, c.Radius
			at += 3
		}
	}
}

// tune takes over the numbers that the server sent, in the buffer.
//
//go:wasmexport tune
func tune(count int32) {
	tuning.Read(buffer[:min(max(0, int(count)), len(buffer))])
	ground.Tune(&tuning)
}

// setCrates takes the places of the crates that stand now from the buffer.
//
//go:wasmexport setCrates
func setCrates(count int32) {
	n := min(int(count), len(crates))
	for i := range n {
		crates[i] = rules.Place{X: buffer[2*i], Y: buffer[2*i+1]}
	}
	ground.Crates = crates[:n]
}

// step moves the player in the buffer by the input behind it. It returns how many bullets
// they fired, and leaves the angle of each behind the input.
//
//go:wasmexport step
func step() int32 {
	at := rules.Place{X: buffer[0], Y: buffer[1]}
	h := rules.Hands{
		Aim: buffer[2], Slot: int(buffer[3]) & 1, Wait: int(buffer[4]),
		Reloading: buffer[5] != 0, Shots: int(buffer[6]), Protected: buffer[7] != 0, Boxed: buffer[8] != 0, Frozen: buffer[17] != 0,
		Pace: int(buffer[15]), Size: int(buffer[16]), PushX: buffer[18], PushY: buffer[19], SlideX: buffer[20], SlideY: buffer[21],
	}
	for i := range h.Slots {
		from := buffer[9+3*i:]
		h.Slots[i] = rules.Held{Gun: rules.GunKind(from[0]), Loaded: int(from[1]), Spare: int(from[2])}
	}
	in := buffer[playerSize:]
	fired := rules.Step(&at, &h, rules.Input{
		MoveX: in[0], MoveY: in[1], Aim: in[2], Shoot: in[3] != 0, Reload: in[4] != 0, Swap: in[5] != 0,
	}, ground, &tuning)

	buffer[0], buffer[1], buffer[2], buffer[3], buffer[4] = at.X, at.Y, h.Aim, float64(h.Slot), float64(h.Wait)
	buffer[5], buffer[6], buffer[7], buffer[8] = number(h.Reloading), float64(h.Shots), number(h.Protected), number(h.Boxed)
	for i, held := range h.Slots {
		to := buffer[9+3*i:]
		to[0], to[1], to[2] = float64(held.Gun), float64(held.Loaded), float64(held.Spare)
	}
	buffer[18], buffer[19], buffer[20], buffer[21] = h.PushX, h.PushY, h.SlideX, h.SlideY
	for i := range fired {
		buffer[playerSize+inputSize+i] = h.PelletAngle(i, &tuning)
	}
	return int32(fired)
}

const inputSize = 8

// flight leaves where a bullet is after every tick in the buffer, starting with 0, each
// with whether it has bounced by then. It returns how many places there are.
//
//go:wasmexport flight
func flight(x, y, angle float64, gun int32) int32 {
	b := rules.NewBullet(rules.Place{X: x, Y: y}, angle, tuning.Gun(rules.GunKind(gun)))
	n := 0
	for flying := true; ; n++ {
		buffer[3*n], buffer[3*n+1], buffer[3*n+2] = b.X, b.Y, number(b.Bounced)
		if !flying {
			return int32(n + 1)
		}
		flying = b.Step(ground)
	}
}

// magazine is how much one holds, for the HUD.
//
//go:wasmexport magazine
func magazine(gun int32) int32 { return int32(tuning.Gun(rules.GunKind(gun)).Magazine) }

// reload is how many ticks it takes, for the HUD.
//
//go:wasmexport reload
func reload(gun int32) int32 { return int32(tuning.Gun(rules.GunKind(gun)).Reload) }

// bulletSize is the radius of its bullets.
//
//go:wasmexport bulletSize
func bulletSize(gun int32) float64 { return tuning.Gun(rules.GunKind(gun)).Size }

// endless is 1 for a gun that never runs out of spare rounds.
//
//go:wasmexport endless
func endless(gun int32) float64 { return number(tuning.Gun(rules.GunKind(gun)).Endless) }

func number(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func main() {}
