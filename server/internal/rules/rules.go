// Package rules holds what the server and the client must compute alike: the map,
// walking, guns and the flight of bullets. The server runs it as it is, and the client as
// WebAssembly (cmd/rules), so that it can show what a key does before the server answers.
//
// Only what decides that belongs here. Damage, deaths, items and creatures are the server's
// own business, in package game.
package rules

import "math"

const (
	TickRate     = 60
	PlayerRadius = 40
	PlayerSpeed  = 300 // units per second
	MaxHealth    = 100

	// boxedPace is how fast somebody walks with a crate over their head.
	boxedPace = 0.6
	// pushStays is how much of a push is left after each tick, until it is hardly there.
	pushStays = 0.9
	leastPush = 0.05
	// MaxStep is the furthest that a push or a slide moves anybody in one tick.
	MaxStep = 60
	// unboxTicks is how long throwing off the crate takes. The gun is busy meanwhile.
	unboxTicks = 15
)

// Input is what a player did during one tick.
type Input struct {
	MoveX, MoveY float64
	Aim          float64
	Shoot        bool
	Reload       bool
	Swap         bool // to the other gun
}

// Place is where something is.
type Place struct{ X, Y float64 }

// Distance to another place.
func (p Place) Distance(to Place) float64 { return math.Hypot(p.X-to.X, p.Y-to.Y) }

// Held is a gun in somebody's hands or on their back.
type Held struct {
	Gun    GunKind
	Loaded int
	Spare  int
}

// usable tells whether a shot can still come out of it.
func (h *Held) usable(t *Tuning) bool {
	return h.Gun != NoGun && (h.Loaded > 0 || h.Spare > 0 || t.Gun(h.Gun).Endless)
}

// Hands is everything besides the place that a player's own inputs change.
type Hands struct {
	Aim   float64
	Slots [2]Held
	Slot  int // the gun in use
	// Wait is how many ticks the gun is busy, with the last shot or with reloading.
	Wait      int
	Reloading bool
	// Shots counts up to 256 and starts again. It decides how the next one scatters.
	Shots int
	// Protected players cannot be hurt. It ends with their first shot.
	Protected bool
	// Boxed players wear an empty crate.
	Boxed bool
	// Pace and Size are in percent of everybody else's.
	Pace, Size int
	// Frozen players can do nothing but look around.
	Frozen bool
	// The push that somebody still feels, and their last own step, in units per tick.
	PushX, PushY, SlideX, SlideY float64
}

// NewHands hold a full revolver.
func NewHands() Hands {
	return Hands{Slots: [2]Held{{Gun: Revolver, Loaded: guns[Revolver].Magazine}}, Pace: 100, Size: 100}
}

// Held is the gun in use.
func (h *Hands) Held() *Held { return &h.Slots[h.Slot] }

// TakeAway removes the gun in use.
func (h *Hands) TakeAway() {
	h.Slots[h.Slot] = Held{}
	h.Slot = 1 - h.Slot
	h.Reloading = false
	h.Wait = swapTicks
}

// Radius is how much room somebody takes.
func (h *Hands) Radius() float64 { return PlayerRadius * float64(h.Size) / 100 }

// Push makes somebody slide off, by so many units per second at first.
func (h *Hands) Push(x, y float64) {
	h.PushX = max(-MaxStep, min(h.PushX+x/TickRate, MaxStep))
	h.PushY = max(-MaxStep, min(h.PushY+y/TickRate, MaxStep))
}

// Step plays one tick of a living player's input. It returns how many bullets left the
// gun; [Hands.PelletAngle] tells where to.
func Step(at *Place, h *Hands, in Input, m *Map, t *Tuning) (fired int) {
	if h.Frozen {
		h.Aim = in.Aim
		return 0
	}
	distance := t.PlayerSpeed / TickRate * t.Gun(h.Held().Gun).Pace * float64(h.Pace) / 100
	if h.Boxed {
		distance *= boxedPace
	}
	length := max(1, math.Hypot(in.MoveX, in.MoveY))
	x, y := turned(in.MoveX/length*distance, in.MoveY/length*distance, t.Steer)
	h.SlideX = h.SlideX*t.Slip + x*(1-t.Slip)
	h.SlideY = h.SlideY*t.Slip + y*(1-t.Slip)
	otherX, otherY := h.PushX+t.WindX/TickRate, h.PushY+t.WindY/TickRate
	next := m.PushOut(Place{at.X + h.SlideX + otherX, at.Y + h.SlideY + otherY}, h.Radius())
	if t.Slip > 0 {
		// Whatever is in the way ends the slide.
		h.SlideX, h.SlideY = next.X-at.X-otherX, next.Y-at.Y-otherY
	}
	h.PushX, h.PushY = lessPush(h.PushX), lessPush(h.PushY)
	*at = next
	h.Aim = in.Aim
	fired = h.useGun(in, t)
	if recoil := t.Gun(h.Held().Gun).Recoil; fired > 0 && recoil != 0 {
		sin, cos := math.Sincos(h.Aim)
		h.Push(-cos*recoil, -sin*recoil)
	}
	return fired
}

func lessPush(push float64) float64 {
	if push *= pushStays; math.Abs(push) < leastPush {
		return 0
	}
	return push
}

func (h *Hands) useGun(in Input, t *Tuning) (fired int) {
	if h.Wait > 0 {
		h.Wait--
	}
	empty := in.Shoot && h.Wait == 0 && !h.Held().usable(t)
	if (in.Swap || empty) && h.Slots[1-h.Slot].usable(t) && !h.Boxed {
		h.Slot = 1 - h.Slot
		h.Reloading = false
		h.Wait = swapTicks
		return 0
	}
	if h.Wait > 0 {
		return 0
	}
	held := h.Held()
	gun := t.Gun(held.Gun)
	if h.Reloading {
		h.Reloading = false
		if gun.Endless {
			held.Loaded = gun.Magazine
		} else {
			taken := max(0, min(gun.Magazine-held.Loaded, held.Spare))
			held.Loaded += taken
			held.Spare -= taken
		}
	}
	switch {
	case h.Boxed:
		if in.Shoot {
			h.Boxed = false
			h.Wait = unboxTicks
		}
		return 0
	case (held.Loaded == 0 || in.Reload && held.Loaded < gun.Magazine) && (gun.Endless || held.Spare > 0):
		h.Reloading = true
		h.Wait = gun.Reload
		return 0
	case in.Shoot && held.Loaded > 0:
		if gun.Magazine < Uncounted {
			held.Loaded--
		}
		h.Wait = gun.Cooldown
		h.Shots = (h.Shots + 1) % 256
		h.Protected = false
		return gun.Pellets
	default:
		return 0
	}
}

// PelletAngle is where a bullet of the last shot flies. It looks random, but is the same
// on both sides, and exactly what an angle on the wire can say.
func (h *Hands) PelletAngle(pellet int, t *Tuning) float64 {
	const steps = 4096 / (2 * math.Pi)
	gun := t.Gun(h.Held().Gun)
	return math.Round((h.Aim+gun.Turn+gun.Scatter*noise(h.Shots, pellet))*steps) / steps
}

// noise is between -1 and 1.
func noise(a, b int) float64 {
	x := uint32(a)*0x9e3779b1 ^ uint32(b)*0x85ebca77 //nolint:gosec // only the bits matter
	x ^= x >> 15
	x *= 0x2c1b3c6d
	x ^= x >> 12
	x *= 0x297a2d39
	x ^= x >> 15
	return float64(x)/(math.MaxUint32/2) - 1
}
