# "I am Dio, let me use The World"
icon = "🔪"
name = "The World"
text = "Whoever holds the clock can stop time with F."
clauses = ["Kill them to take the clock."]
guns = {"knives": {"base": "shotgun", "title": "Knives", "look": "🔪", "bullet": "🔪", "pellets": 3, "damage": 18, "speed": 1300, "life": 0.8, "scatter": 9, "cooldown": 0.18, "magazine": 24, "reload": 1.5, "size": 12, "bounces": 0, "endless": 1}}

WAIT = 14

def holder():
    for p in players():
        if p.id == state.get("holder"):
            return p
    return None

def hand_over(p):
    state["holder"] = p.id
    state["ready"] = seconds() + 3
    for o in players(alive=False):
        o.beacon = ""
        o.tint = ""
        o.status = ""
    p.beacon = "THE WORLD"
    p.tint = "#ffd23f"
    p.give("knives")

def on_start():
    named = [p for p in players() if p.name == "Bean"]
    if named or players():
        hand_over(named[0] if named else choice(players()))

def on_spawn(p):
    if not state.get("holder"):
        hand_over(p)
    elif p.id == state["holder"]:
        p.give("knives")

def on_death(victim, killer, cause):
    if victim.id == state.get("holder") and killer and killer.kind == "player" and killer != victim:
        hand_over(killer)

# Everything they throw now hangs in front of its target, until time goes on.
def on_power(p):
    if p.id != state.get("holder") or seconds() < state["ready"]:
        return
    state["ready"] = seconds() + WAIT
    p.say("ZA WARUDO!", 2)
    stop_time(p, 4)
    after(4, p.say, "Time moves again", 1.5)

def on_tick():
    p = holder()
    if p:
        left = state["ready"] - seconds()
        p.status = "F stops time" if left <= 0 else "The World in %d" % (int(left) + 1)
