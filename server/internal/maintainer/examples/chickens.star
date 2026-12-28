icon = "🐔"
name = "Chicken guns"
text = "Every gun shoots chickens. They look for somebody else to peck."
creatures = {"chicken": {"look": "🐔", "mind": "chase", "health": 12, "speed": 240, "damage": 6, "every": 0.8, "size": 44, "lifetime": 12, "drops": []}}
guns = {"all": {"bullet": "🐔", "damage": 5, "speed": 700}}

def on_bullet_end(b):
    if b.hit == None and random() < 0.6:
        spawn("chicken", b.x, b.y, owner=b.owner)
