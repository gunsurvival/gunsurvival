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
	fastPace  = 1.22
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
func (h *Held) usable() bool {
	return h.Gun != NoGun && (h.Loaded > 0 || h.Spare > 0 || h.Gun.Stats().Endless)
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
	// Fast players had coffee.
	Fast bool
	// Frozen players can do nothing but look around.
	Frozen bool
}

// NewHands hold a full revolver.
func NewHands() Hands {
	return Hands{Slots: [2]Held{{Gun: Revolver, Loaded: guns[Revolver].Magazine}}}
}

// Held is the gun in use.
func (h *Hands) Held() *Held { return &h.Slots[h.Slot] }

// TakeAway removes the gun in use. Nobody is ever left without any.
func (h *Hands) TakeAway() {
	h.Slots[h.Slot] = Held{}
	h.Slot = 1 - h.Slot
	h.Reloading = false
	h.Wait = swapTicks
	if h.Slots[h.Slot].Gun == NoGun {
		h.Slots[h.Slot] = NewHands().Slots[0]
	}
}

// Step plays one tick of a living player's input. It returns how many bullets left the
// gun; [Hands.PelletAngle] tells where to.
func Step(at *Place, h *Hands, in Input, m *Map) (fired int) {
	if h.Frozen {
		h.Aim = in.Aim
		return 0
	}
	distance := float64(PlayerSpeed) / TickRate * h.Held().Gun.Stats().Pace
	if h.Boxed {
		distance *= boxedPace
	}
	if h.Fast {
		distance *= fastPace
	}
	length := max(1, math.Hypot(in.MoveX, in.MoveY))
	*at = m.PushOut(Place{at.X + in.MoveX/length*distance, at.Y + in.MoveY/length*distance}, PlayerRadius)
	h.Aim = in.Aim
	return h.useGun(in)
}

func (h *Hands) useGun(in Input) (fired int) {
	if h.Wait > 0 {
		h.Wait--
	}
	empty := in.Shoot && h.Wait == 0 && !h.Held().usable()
	if (in.Swap || empty) && h.Slots[1-h.Slot].usable() && !h.Boxed {
		h.Slot = 1 - h.Slot
		h.Reloading = false
		h.Wait = swapTicks
		return 0
	}
	if h.Wait > 0 {
		return 0
	}
	held := h.Held()
	gun := held.Gun.Stats()
	if h.Reloading {
		h.Reloading = false
		if gun.Endless {
			held.Loaded = gun.Magazine
		} else {
			taken := min(gun.Magazine-held.Loaded, held.Spare)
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
		held.Loaded--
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
func (h *Hands) PelletAngle(pellet int) float64 {
	const steps = 4096 / (2 * math.Pi)
	scatter := h.Held().Gun.Stats().Scatter * noise(h.Shots, pellet)
	return math.Round((h.Aim+scatter)*steps) / steps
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
