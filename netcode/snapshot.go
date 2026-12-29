package netcode

import "slices"

// keptSnapshots is how many sent snapshots a client may still name as its newest:
// about two seconds at 30 per second. The client keeps as many.
const keptSnapshots = 64

// Kind is a kind of entity: player, bullet, unit.
type Kind struct {
	Name   string  `json:"name"`
	Fields []Field `json:"fields"`
}

type entity struct {
	id     uint32
	values []uint32 // raw, one for each field of the kind
}

// Snapshot is one moment of the world as one player may know it.
type Snapshot struct {
	kinds    []Kind
	tick     uint32
	entities [][]entity // by kind, ordered by ID
	// inputSeq is the player's last input that the snapshot includes.
	inputSeq uint32
}

func newSnapshot(kinds []Kind, tick uint32) *Snapshot {
	return &Snapshot{kinds: kinds, tick: tick, entities: make([][]entity, len(kinds))}
}

// Add records an entity. kind is an index into [Realtime.Entities] and values are in the
// order of its fields. IDs must be unique within a kind and never used again.
func (s *Snapshot) Add(kind int, id uint32, values ...float64) {
	fields := s.kinds[kind].Fields
	if len(values) != len(fields) {
		panic("netcode: " + s.kinds[kind].Name + " needs one value for each field")
	}
	raw := make([]uint32, len(fields))
	for i, f := range fields {
		raw[i] = f.toRaw(values[i])
	}
	s.entities[kind] = append(s.entities[kind], entity{id: id, values: raw})
}

func (s *Snapshot) sort() {
	for _, list := range s.entities {
		slices.SortFunc(list, func(a, b entity) int { return int(a.id) - int(b.id) })
	}
}

// snapshotEncoder writes snapshots for one client: only what differs from the newest
// snapshot that client is known to have. A lost snapshot is never sent again; the
// next one simply differs in more places.
type snapshotEncoder struct {
	sent [keptSnapshots]*Snapshot
	next int
}

// echo lets a client measure how far away the server is.
type echo struct {
	seq  uint32 // newest input that arrived, played or not
	held uint32 // milliseconds since then
}

// encode writes: tick, how many ticks older the base is (0 for none), the player's own
// newest input, how many newer ones have arrived, how many milliseconds ago the last of them did, then for each kind the changes to each entity of the base and the new
// entities.
func (e *snapshotEncoder) encode(s *Snapshot, ack uint32, heard echo) []byte {
	base := e.find(ack)
	e.sent[e.next%keptSnapshots] = s
	e.next++

	var w bitWriter
	w.number(s.tick)
	if base == nil {
		w.number(0)
	} else {
		w.number(s.tick - base.tick)
	}
	w.number(s.inputSeq)
	w.number(max(heard.seq, s.inputSeq) - s.inputSeq)
	w.number(heard.held)
	for kind, k := range s.kinds {
		var old []entity
		if base != nil {
			old = base.entities[kind]
		}
		writeEntities(&w, k.Fields, old, s.entities[kind])
	}
	return w.data
}

func (e *snapshotEncoder) find(tick uint32) *Snapshot {
	for _, s := range &e.sent {
		if s != nil && s.tick == tick {
			return s
		}
	}
	return nil
}

// writeEntities needs both lists ordered by ID.
func writeEntities(w *bitWriter, fields []Field, old, now []entity) {
	var added []entity
	for _, before := range old {
		for len(now) > 0 && now[0].id < before.id {
			added = append(added, now[0])
			now = now[1:]
		}
		if len(now) == 0 || now[0].id != before.id {
			w.flag(true) // changed
			w.flag(true) // gone
			continue
		}
		writeChange(w, fields, before.values, now[0].values)
		now = now[1:]
	}
	added = append(added, now...)
	w.number(uint32(len(added))) //nolint:gosec // never that many
	for _, e := range added {
		w.number(e.id)
		for i, f := range fields {
			w.bits(e.values[i], f.bits())
		}
	}
}

func writeChange(w *bitWriter, fields []Field, before, now []uint32) {
	if slices.Equal(before, now) {
		w.flag(false)
		return
	}
	w.flag(true)
	w.flag(false) // not gone
	for i, f := range fields {
		w.flag(before[i] != now[i])
		if before[i] != now[i] {
			writeValue(w, f, before[i], now[i])
		}
	}
}

// writeValue writes a large number as a small difference (0), a larger difference (10)
// or whole (11).
func writeValue(w *bitWriter, f Field, before, now uint32) {
	size := f.bits()
	if size <= wholeBits {
		w.bits(now, size)
		return
	}
	small, large := differenceBits(size)
	d := int(now) - int(before)
	w.flag(!fits(d, small))
	if fits(d, small) {
		w.bits(uint32(d), small) //nolint:gosec // two's complement, cut to its low bits
		return
	}
	w.flag(!fits(d, large))
	if fits(d, large) {
		w.bits(uint32(d), large) //nolint:gosec // two's complement, cut to its low bits
		return
	}
	w.bits(now, size)
}

func differenceBits(size int) (small, large int) { return size * 5 / 8, size * 13 / 16 }

// fits tells whether v fits in n bits as two's complement.
func fits(v, n int) bool {
	limit := 1 << (n - 1)
	return v >= -limit && v < limit
}
