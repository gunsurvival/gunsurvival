# "every bullet is a boomerang"
icon = "🪃"
name = "Boomerangs"
text = "Every bullet flies out, turns around, and comes back to where it was thrown."
clauses = ["It hits on the way out and on the way back.", "Stand where it lands to catch it: that gives back the round.", "Your own never hurts you."]
guns = {"all": {"bullet": "🪃", "returns": 1, "speed": 1000, "life": 1.3, "size": 20, "scatter": 2, "bounces": 0}}

def show(p):
    p.status = "Caught: %d" % state.get(p.id, 0)

def on_spawn(p):
    show(p)

def on_start():
    for p in players():
        show(p)

def on_bullet_end(b):
    p = b.owner
    if not p or p.kind != "player" or b.hit or p.dist((b.x, b.y)) > 130:
        return
    state[p.id] = state.get(p.id, 0) + 1
    p.ammo += 1
    effect("sparkle", p.x, p.y)
    show(p)
