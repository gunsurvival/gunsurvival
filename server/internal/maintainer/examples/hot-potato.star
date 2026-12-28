# "somebody has a bomb and has to pass it on"
icon = "💣"
name = "Hot potato"
text = "Whoever has the bomb runs faster and passes it on by touch. After 15 seconds it goes off."
clauses = ["Touch somebody to pass it on.", "Whoever stands close when it goes off dies too."]

def pass_to(p):
    old = state.get("holder")
    if old:
        old.beacon = ""
        old.pace = 1
    state["holder"] = p
    state["safe_until"] = seconds() + 1
    p.beacon = "BOMB"
    p.pace = 1.3
    p.say("Not mine!")

def on_start():
    start_round()

def start_round():
    p = choice(players())
    if not p:
        after(3, start_round)
        return
    state["boom_at"] = seconds() + 15
    pass_to(p)
    announce("%s has the bomb" % p.name)

def on_touch(p, other):
    if state.get("holder") == p and other.kind == "player" and seconds() > state["safe_until"]:
        pass_to(other)

def on_tick():
    p = state.get("holder")
    if not p:
        return
    left = state["boom_at"] - seconds()
    for other in players(alive=False):
        other.status = "Boom in %d" % max(0, left)
    if left <= 0:
        explode(p.x, p.y, radius=250, damage=80)
        state["holder"] = None
        p.beacon = ""
        p.pace = 1
        after(4, start_round)
