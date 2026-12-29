icon = "🎲"
name = "Everything"
text = "A little of all that laws can do."
world = {"player_speed": 420, "slip": 0.9, "wind_x": 60, "max_health": 200, "regen": 2, "dark": 1, "start": ["medkit", "box"], "crates": 5, "looting": 0, "bot_skill": 0.8, "bot_nerve": 0.9}
guns = {"all": {"recoil": 300, "knock": 500, "bounces": 4, "edges": 1}, "egg": {"base": "bazooka", "look": "🥚", "bullet": "🥚", "curve": 90, "blast": 120}}
creatures = {
    "boss": {"look": "sprite:elephant", "mind": "charge", "health": 900, "size": 200, "damage": 30, "count": 1, "drops": ["egg", "sudo"]},
    "bee": {"look": "🐝", "mind": "circle", "health": 5, "size": 24, "speed": 500, "damage": 2, "every": 0.5, "lifetime": 20},
    "turret": {"look": "🗼", "mind": "shoot", "gun": "egg", "speed": 0, "every": 3},
    "daemon": {"count": 0},
}
looks = {"rock": "🍞", "ground": "#334455", "player": "sprite:gopher"}
screen = {"turn": 180, "zoom": 1.2, "filter": "sepia", "color": "#ff0000", "wobble": 0.3}

def on_start():
    for c in crates():
        c.push(300, -200)
        c.teleport(c.x + 40, c.y)
    for b in bushes() + rocks():
        if players()[0].dist(b) < b.radius:
            print("inside of", b.x, b.y, len(items()))
    print("ready", randint(1, map_size / 2))
    announce("Chaos!")
    every(5, storm)
    after(2, lambda: spawn("turret", *free_place()))
    z = zone(map_size / 2, map_size / 2, radius=400, color="#00ff00", seconds=60, label="heals")
    z.follow(players()[0])
    z.beacon = "HEALS"
    players()[0].beacon = "RUN"
    print(z.beacon)

def storm():
    p = choice(players())
    if p:
        explode(p.x + 200, p.y, radius=100, damage=20)
        effect("honk", p.x, p.y)
    change(world={"steer": randint(-20, 20)}, guns={"egg": {"damage": 40}})

def on_touch(p, other):
    if other.kind == "zone":
        p.heal(1)
    elif other.kind == "player":
        p.push_from(other, 800)

def on_spawn(p):
    p.team = p.id % 2 + 1
    p.label = "team %d" % p.team
    p.tint = "#ff0000" if p.team == 1 else "#0000ff"
    bee = spawn("bee", p.x, p.y, owner=p)
    bee.label = p.name
    bee.size = 2
    p.size = 0.7 + random()
    p.pace = 1.2

def on_hit(target, attacker, damage, gun):
    if gun == "egg":
        return damage * 2

def on_death(victim, killer, cause):
    state[victim] = state.get(victim, 0) + 1
    if killer and killer != victim:
        killer.look = "👑"
        killer.say("%s died %d times" % (victim.name, state[victim]))
        killer.max_health = 300

def on_shoot(p, gun):
    if p.still > 2:
        p.shoot("paintgun", p.aim + 180)
        return False

def on_taunt(p):
    p.hide(3)
    for t in near(p, 500):
        t.push_from(p, -900)

def on_power(p):
    p.teleport(*free_place())

def on_creature_death(c, killer):
    drop("ammo", c.x, c.y)

def on_join(p):
    p.status = "%s joined" % p.name
    p.give("egg")

def on_bot(p):
    if not p.bot:
        return {"flee": [creatures()[0], (0, 0)] if creatures() else (0, 0), "press": "taunt"}
    if p.id % 2:
        return {"hunt": players()[0], "near": 200, "shoot": random() < 0.5}
    return {"go": bushes()[0], "stay": random() < 0.1}
