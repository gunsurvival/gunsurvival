package law

import (
	"maps"
	"slices"

	"github.com/gunsurvival/gunsurvival/server/internal/rules"
)

func (l *Law) apply(b *Book, names *Names) {
	for name, v := range l.world {
		find(worldKnobs, name).set(b, v)
	}
	if l.start != nil {
		b.World.Start = l.start
	}
	if l.gun != nil {
		b.World.Gun = *l.gun
	}
	if l.loot != nil {
		b.World.Loot = l.loot
	}
	maps.Copy(b.Looks, l.looks)
	for name, v := range l.screen {
		find(screenKnobs, name).set(&b.Screen, v)
	}
	if l.filter != "" {
		b.Screen.Filter = l.filter
	}
	if l.color != "" {
		b.Screen.Color = l.color
	}
	// What is said about all guns comes first, so that a law can make exceptions.
	if change, ok := l.guns[allGuns]; ok {
		for kind := rules.GunKind(1); kind < rules.MaxGuns; kind++ {
			if b.Tuning.Guns[kind].Pellets > 0 {
				change.apply(b, kind)
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(l.guns)) {
		change := l.guns[name]
		if name == allGuns {
			continue
		}
		kind, known := b.Guns[name]
		if !known {
			at, free := number(names.guns, name, int(rules.FirstNewGun), rules.MaxGuns)
			if !free {
				continue
			}
			kind = rules.GunKind(at)
			b.Guns[name] = kind
			base := b.Guns[change.base]
			b.Tuning.Guns[kind], b.GunLooks[kind] = b.Tuning.Guns[base], b.GunLooks[base]
			if b.GunLooks[kind].Held == "" {
				b.GunLooks[kind].Held = "sprite:" + change.base
			}
		}
		change.apply(b, kind)
	}
	for _, name := range slices.Sorted(maps.Keys(l.creatures)) {
		change := l.creatures[name]
		kind := b.creature(name)
		if kind < 0 {
			at, free := number(names.creatures, name, FirstNewCreature, MaxCreatures)
			if !free {
				continue
			}
			kind = at
			b.Creatures[kind] = Creature{Name: name, Radius: 32, Health: 40, Speed: 180, Sight: 600, Every: second}
		}
		change.apply(&b.Creatures[kind])
	}
}

func (c *gunChange) apply(b *Book, kind rules.GunKind) {
	g := gun{&b.Tuning.Guns[kind], &b.GunLooks[kind]}
	for name, v := range c.numbers {
		find(gunKnobs, name).set(&g, v)
	}
	if c.look.Name != "" {
		g.look.Name, g.look.Title = c.look.Name, ""
	}
	if c.look.Title != "" {
		g.look.Title = c.look.Title
	}
	if c.look.Held != "" {
		g.look.Held = c.look.Held
	}
	if c.look.Bullet != "" {
		g.look.Bullet = c.look.Bullet
	}
}

func (c *creatureChange) apply(to *Creature) {
	to.Changed = true
	for name, v := range c.numbers {
		find(creatureKnobs, name).set(to, v)
	}
	for name, text := range c.texts {
		switch name {
		case lookKey:
			to.Look = text
		case mindKey:
			to.Mind = text
		case gunKey:
			to.Gun = text
		case titleKey:
			to.Title = text
		default:
		}
	}
	if c.drops != nil {
		to.Drops = c.drops
	}
}
