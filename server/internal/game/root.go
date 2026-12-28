package game

import (
	"github.com/mlange-42/ark/ecs"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

const rootTicks = 7 * rules.TickRate

// becomeRoot makes somebody untouchable. The incident is reported: to everybody, with
// directions.
func (w *World) becomeRoot(player ecs.Entity) {
	p := w.player.Get(player)
	p.root = rootTicks
	w.warnings = append(w.warnings, Warning{Sudo, p.seat.ID})
	w.happen(Rooted, *w.place.Get(player))
}
