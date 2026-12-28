package protocol

import "errors"

var errShort = errors.New("message is too short")

// bitWriter packs numbers without padding, lowest bit first.
type bitWriter struct {
	data []byte
	used int // bits used in the last byte; 0 means it is full
}

func (w *bitWriter) bits(v uint32, n int) {
	for n > 0 {
		if w.used == 0 {
			w.data = append(w.data, 0)
		}
		take := min(8-w.used, n)
		w.data[len(w.data)-1] |= byte(v&(1<<take-1)) << w.used //nolint:gosec // at most 8 bits are left after the mask
		w.used = (w.used + take) % 8
		v >>= take
		n -= take
	}
}

func (w *bitWriter) flag(v bool) {
	if v {
		w.bits(1, 1)
	} else {
		w.bits(0, 1)
	}
}

// number writes small values in few bits: groups of four, each followed by
// whether another one comes.
func (w *bitWriter) number(v uint32) {
	for {
		w.bits(v&15, 4)
		v >>= 4
		w.flag(v != 0)
		if v == 0 {
			return
		}
	}
}

// bitReader reads what bitWriter wrote. After the end it returns zeros and sets err.
type bitReader struct {
	data []byte
	at   int // in bits
	err  error
}

func (r *bitReader) bits(n int) uint32 {
	if r.at+n > len(r.data)*8 {
		r.err = errShort
		return 0
	}
	var v uint32
	for i := 0; i < n; {
		offset := r.at % 8
		take := min(8-offset, n-i)
		v |= uint32(r.data[r.at/8]>>offset&(1<<take-1)) << i
		i += take
		r.at += take
	}
	return v
}

func (r *bitReader) flag() bool { return r.bits(1) == 1 }

func (r *bitReader) number() uint32 {
	var v uint32
	for shift := 0; shift < 32; shift += 4 {
		v |= r.bits(4) << shift
		if !r.flag() {
			return v
		}
	}
	r.err = errors.New("number is too long")
	return 0
}
