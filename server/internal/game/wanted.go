package game

// As in the Culling Game: a law is worth a hundred of them.
const (
	pointsForPlayer   = 5
	pointsForCreature = 1
	pointsForBot      = 1
	mostPoints        = 999
	// One of so many points of the victim goes to the killer, so a fortune is never safe.
	spoils = 5
)

// rob pays for a kill, and returns how much the killer got.
func (w *World) rob(killer, victim *Seat) int {
	if victim.Bot {
		w.earn(killer, pointsForBot)
		return pointsForBot
	}
	taken := victim.Points / spoils
	victim.Points -= taken
	w.earn(killer, taken+pointsForPlayer)
	return taken + pointsForPlayer
}

func (w *World) earn(s *Seat, points int) {
	if s.Bot {
		return
	}
	s.Points = min(mostPoints, s.Points+points)
	w.want()
}

// want finds whom everybody should stop: somebody who can pay for a wish. It stays with
// them until they do, or until enough of it was taken from them.
func (w *World) want() {
	canPay := func(s *Seat) bool { return s != nil && s.Name != "" && w.WishPrice > 0 && s.Points >= w.WishPrice }
	if canPay(w.seat(w.wanted)) {
		return
	}
	var richest *Seat
	for _, s := range w.seats {
		if canPay(s) && (richest == nil || s.Points > richest.Points) {
			richest = s
		}
	}
	w.wanted = 0
	if richest != nil {
		w.wanted = richest.ID
		w.warnings = append(w.warnings, Warning{Wish, richest.ID})
	}
}
