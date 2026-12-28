package netcode

import (
	"math"
	"math/bits"
)

// wholeBits is the size up to which a field is sent whole when it changes. Larger
// ones are sent as the difference.
const wholeBits = 12

// Field is a number that an input or an entity has, and how exactly it travels. The
// client learns the fields from the server when it connects.
type Field struct {
	Name string  `json:"name"`
	Min  float64 `json:"min"`
	Max  float64 `json:"max"`
	// Steps is how many equal steps lie between Min and Max.
	Steps uint32 `json:"steps"`
	// Wraps marks an angle: Max is the same as Min.
	Wraps bool `json:"wraps,omitempty"`
	// Discrete values, such as health, jump. Others are blended between snapshots.
	Discrete bool `json:"discrete,omitempty"`
}

// Range is a number between low and high, rounded to a multiple of step from low.
func Range(name string, low, high, step float64) Field {
	const slack = 1e-6 // division may land just above a whole number
	steps := math.Ceil((high-low)/step - slack)
	return Field{Name: name, Min: low, Max: low + steps*step, Steps: uint32(steps)}
}

// Angle is in radians, in 4096 steps per turn.
func Angle(name string) Field {
	return Field{Name: name, Max: 2 * math.Pi, Steps: 4096, Wraps: true}
}

// Count is a whole number from 0 to most that changes in jumps.
func Count(name string, most uint32) Field {
	return Field{Name: name, Max: float64(most), Steps: most, Discrete: true}
}

// Flag is 0 or 1.
func Flag(name string) Field { return Count(name, 1) }

func (f Field) bits() int {
	if f.Wraps {
		return bits.Len32(f.Steps - 1)
	}
	return bits.Len32(f.Steps)
}

func (f Field) toRaw(v float64) uint32 {
	steps := float64(f.Steps)
	raw := math.Round((v - f.Min) * steps / (f.Max - f.Min))
	if f.Wraps {
		raw = math.Mod(raw, steps)
		if raw < 0 {
			raw += steps
		}
	}
	if math.IsNaN(raw) {
		return 0
	}
	return uint32(max(0, min(raw, steps)))
}

// fromRaw is written like the one in ts/src/field.ts, down to the order of the operations:
// client and server must get the very same number.
func (f Field) fromRaw(raw uint32) float64 {
	return f.Min + float64(raw)*(f.Max-f.Min)/float64(f.Steps)
}
