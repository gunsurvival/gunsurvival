# "Bean's gun should shoot ducks, and everybody else should be tiny"
icon = "🦆"
name = "Bean's ducks"
text = "Bean shoots ducks that explode. Everybody else is tiny and quick."
guns = {"duck_gun": {"base": "shotgun", "look": "🦆", "bullet": "🦆", "pellets": 3, "damage": 20, "blast": 70, "speed": 600, "life": 1, "bounces": 3, "size": 14, "endless": 1}}

def dress(p):
    if p.name == "Bean":
        p.give("duck_gun")
        p.look = "🦆"
    else:
        p.size = 0.5
        p.pace = 1.2

def on_start():
    for p in players():
        dress(p)

# Also for those who come back or come later.
def on_spawn(p):
    dress(p)
