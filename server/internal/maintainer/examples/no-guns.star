icon = "👊"
name = "Fists only"
text = "Guns are gone. There are only fists, and they hit hard."
world = {"gun": "fist", "loot": {"medkit": 10, "box": 3, "java": 1, "php": 1}}
guns = {"fist": {"base": "revolver", "look": "👊", "bullet": "👊", "damage": 34, "life": 0.08, "speed": 1200, "cooldown": 0.35, "magazine": 255, "size": 20, "knock": 900}}

def on_start():
    for p in players():
        p.disarm()
        p.give("fist")

def on_pickup(p, thing):
    if len(p.guns) > 1:
        p.disarm()
        p.give("fist")
