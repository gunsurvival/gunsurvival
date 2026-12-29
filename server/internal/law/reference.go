package law

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Hooks are the functions of a law that the game calls, with what they get. A function may
// take fewer arguments than there are.
var Hooks = map[string]string{
	"on_start":          "() when the law comes into force. Players are there already",
	"on_tick":           "() 10 times per second",
	"on_join":           "(player) somebody new plays",
	"on_spawn":          "(player) came to life, also for the first time",
	"on_death":          "(victim, killer, cause) a player died. killer is a player or None; cause such as \"bullet\", \"blast\", \"daemon\", \"law\"",
	"on_hit":            "(target, attacker, damage, gun) a player is about to lose health. Return a number to change the damage, 0 for none. attacker can be None, gun is a name or \"\"",
	"on_shoot":          "(player, gun) pulled the trigger. Return False and no bullet comes out",
	"on_bullet_end":     "(bullet) hit something or fell. bullet has x, y, gun, angle, owner (player or None), hit (what it hit or None)",
	"on_touch":          "(player, other) 10 times per second while a player touches another player or a creature",
	"on_pickup":         "(player, thing) took something, by its name",
	"on_taunt":          "(player) pressed T",
	"on_power":          "(player) pressed F or the right mouse button",
	"on_creature_hit":   "(creature, attacker, damage, gun) as on_hit",
	"on_creature_death": "(creature, killer)",
	"on_bot":            "(player) what a bot should do. Package game knows the rest",
}

// Reference describes the settings of a law to whoever writes one, with the values of the
// game as it is now.
func Reference(b *Book) string {
	var to strings.Builder
	to.WriteString("world = {...}\n")
	describe(&to, worldKnobs, b)
	fmt.Fprintf(&to, "  gun: name of the gun that everybody comes to life with, now %q. \"\" is empty hands\n", b.World.Gun)
	to.WriteString("  start: list of things everybody gets on top of that\n")
	fmt.Fprintf(&to, "  loot: dict of what crates hold to how likely it is, now %v\n", b.World.Loot)

	to.WriteString("\nguns = {\"<name>\": {...}}, where \"all\" stands for every gun\n")
	describe(&to, gunKnobs, nil)
	to.WriteString("  look: what is in the hands. bullet: what flies. base: for a new gun, the one it starts as. title: what players read, such as \"Súng trứng\"; else it is <name>\n")
	for kind := 1; kind < len(GunNames); kind++ {
		g := gun{&b.Tuning.Guns[kind], &b.GunLooks[kind]}
		fmt.Fprintf(&to, "  %s now:", GunNames[kind])
		for _, k := range gunKnobs {
			if v := k.get(&g); v != 0 {
				fmt.Fprintf(&to, " %s %.4g", k.name, v)
			}
		}
		to.WriteString("\n")
	}

	to.WriteString("\ncreatures = {\"<name>\": {...}}\n")
	describe(&to, creatureKnobs, nil)
	fmt.Fprintf(&to, "  look, title (what players read, such as \"Gà con\"; else it is <name>), drops (list of things), gun (for mind \"shoot\"), mind: one of %s\n    guard stays around its owner and goes for whoever comes near; follow, circle: around their owner; charge: runs straight at somebody\n", strings.Join(Minds, ", "))
	var here []string
	for i := range b.Creatures {
		if c := &b.Creatures[i]; c.Name != "" && c.Radius > 0 {
			here = append(here, fmt.Sprintf("%s (health %d, speed %.4g)", c.Name, c.Health, c.Speed))
		}
	}
	fmt.Fprintf(&to, "  There are already %s\n", strings.Join(here, ", "))

	to.WriteString("\nlooks = {\"<thing>\": look}\n  ")
	for _, name := range slices.Sorted(maps.Keys(lookNames)) {
		to.WriteString(name)
		if doc := lookNames[name]; doc != "" {
			fmt.Fprintf(&to, " (%s)", doc)
		}
		to.WriteString("  ")
	}
	to.WriteString("\n\nscreen = {...}, how everybody sees the game\n")
	describe(&to, screenKnobs, &b.Screen)
	fmt.Fprintf(&to, "  filter: one of %s\n  color: such as \"#ff0000\", faintly over everything\n", strings.Join(Filters, ", "))

	fmt.Fprintf(&to, "\nA look is one emoji or a very short text, \"sprite:<name>\", or \"pic:<id>\" from the pictures tool.\nSprites: %s\nEmoji that are drawn in the style of the game, so take one of them if it fits: %s\n",
		strings.Join(Sprites, ", "), strings.Join(Drawn, " "))
	fmt.Fprintf(&to, "Things that can lie on the ground: the guns, %s\n", strings.Join(OtherThings, ", "))
	return to.String()
}
