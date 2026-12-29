"""Writes the mock-ups to .superdesign/mockups/, from the game's own CSS and pictures."""
import base64, pathlib, re

ROOT = pathlib.Path(__file__).resolve().parents[2]
SPRITES = ROOT / "client/src/assets/sprites"
OUT = ROOT / ".superdesign/mockups"

def data(path, mime):
    return f"data:image/{mime};base64,{base64.b64encode(path.read_bytes()).decode()}"

def sprite(name):
    vector = SPRITES / f"{name}.svg"
    return data(vector, "svg+xml") if vector.exists() else data(SPRITES / f"{name}.png", "png")

CSS = re.sub(r'@import "@fontsource.*\n', "", (ROOT / "client/src/ui/ui.css").read_text())
MATCH = data(ROOT / ".superdesign/assets/match.webp", "webp")
FONTS = "https://fonts.googleapis.com/css2?family=Bungee&family=Baloo+2:wght@700;800&display=swap"
CROWN = '<svg viewBox="0 0 34 26" aria-hidden="true"><path d="M4 23 2 5l9 7 6-10 6 10 9-7-2 18z" fill="#ffd23f" stroke="#20262b" stroke-width="3" stroke-linejoin="round"/></svg>'

def page(name, title, body, width=1440, height=810):
    (OUT / f"{name}.html").write_text(f"""<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{title}</title>
<script src="https://cdn.tailwindcss.com"></script>
<script src="https://code.iconify.design/iconify-icon/2.1.0/iconify-icon.min.js"></script>
<link rel="stylesheet" href="{FONTS}">
<style>{CSS}
.canvas {{ position: relative; width: {width}px; height: {height}px; overflow: hidden; background: url({MATCH}) center / cover; }}
.canvas .ui {{ position: absolute; }}
</style>
</head>
<body>
<div class="canvas"><div class="ui">{body}</div></div>
</body>
</html>
""")

def feed(*lines):
    items = "".join(f'<li class="panel{" mine" if mine else ""}">{text}</li>' for text, mine in lines)
    return f'<ol class="feed">{items}</ol>'

ICONS = dict(re.findall(r'(\w+): "(.)', (ROOT / "client/src/assets/emoji.ts").read_text()))
NAMES = {sign: name for name, sign in ICONS.items()}

def emoji(sign):
    drawn = ROOT / f"client/src/assets/icons/{NAMES.get(sign)}.svg"
    if drawn.exists():
        return data(drawn, "svg+xml")
    if sign in NAMES:
        return sprite(NAMES[sign])
    svg = f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><text x="16" y="26" font-size="26" text-anchor="middle">{sign}</text></svg>'
    return "data:image/svg+xml;base64," + base64.b64encode(svg.encode()).decode()

def law(number, name, more=""):
    return f'<li class="panel"><details{" open" if more else ""}><summary><b class="number">{number}</b>{name}</summary><div class="more">{more}</div></details><i class="time-left" style="animation:none;transform:scaleX(.6)"></i></li>'

def idea(text):
    return f'<li><button class="idea" type="button">{text}</button></li>'

def left(*laws, pull=""):
    return f'<div class="left-column">{BOARD}<ol class="laws">{"".join(laws)}</ol><ol class="pulls">{pull}</ol></div>'

NEW_LAW = '<button class="new-law ready" type="button"><kbd class="key">L</kbd><span>Make a wish</span><strong class="points">112/100</strong></button>'
RUNTIME = f'<div class="runtime"><img src="{sprite("gopher")}" alt=""><div><strong>Go</strong><kbd class="key">F</kbd><span>sends out a goroutine</span></div></div>'
CHAT = '<section class="chat open"><ol><li><b>Khoai Lang</b> who is in the crate</li><li><b>Uncle Ricochet</b> nobody</li></ol><form><input aria-label="Say something" placeholder="Say it to everybody"></form></section>'
REVIEW = '<li class="panel"><p class="wish">Khoai Lang: make it a horror game</p><p class="stage">Draws the thing in the fog</p></li>'

def ping(ms, mood=""):
    return f'<span class="ping {mood}"><i class="bars"><i></i><i></i><i></i></i><span>{ms} ms</span></span>'

BOARD = f"""<section class="panel board"><header><h2>Most wanted</h2>{ping(24)}</header><ol>
<li>{CROWN}<span class="who">Uncle Ricochet</span><span>14</span></li>
<li><span>2</span><span class="who">Khoai Lang</span><span>11</span></li>
<li class="me"><span>3</span><span class="who">Bean</span><span>9</span></li>
</ol></section>"""

FEED = feed(
    ("<b>Khoai Lang</b> turned <b>Daemon Snack</b> into confetti", False),
    ("<b>Reload Enjoyer</b> lost a duel against a rock", False),
    ("<b>Bean</b> deleted <b>Bush Wookiee</b> from far away", True),
)

def keys(*pairs):
    return "".join("<li>" + "".join(f'<kbd class="key">{k}</kbd>' for k in ks) + f"{what}</li>" for ks, what in pairs)

page("menu", "Menu", f"""<main class="menu">
<h1 class="logo"><img src="{sprite('bandit')}" alt="" style="rotate:24deg"><span><span>Gun</span><span class="second">Survival</span></span></h1>
<p class="splash outlined">Some crates have legs. Do not ask.</p>
<form class="enter"><input aria-label="Your name" placeholder="Name, or don't" value="Bean"><button class="button" type="button"><span>Play</span></button></form>
<ul class="keys outlined">{keys(("WASD","run"),(("Click",),"shoot"),(("R",),"reload"),("Q","other gun"),("E","take"),("F","use runtime"),("T","regret"),(("Enter",),"talk"),("L","make a wish"))}</ul>
<div class="corner left outlined"><span>7 idiots in there right now</span></div>
<div class="corner right outlined"><button type="button">Sound: on</button><a id="source" href="https://github.com/gunsurvival/gunsurvival">Source (AGPL-3.0)</a></div>
</main>""")

def slot(key, gun, ammo, spare, classes="", reloading=""):
    return f"""<div class="slot {classes}"><span class="slot-key">{key}</span>{reloading}<img src="{sprite(gun)}" alt=""><span class="ammo">{ammo} <small>{spare}</small></span></div>"""

GUNS = f'<div class="guns">{slot(1, "revolver", 6, "∞")}{slot(2, "shotgun", 3, "/ 10", "held")}</div>'

page("hud", "In the game", f"""{left(law(1, "Chicken guns"), law(3, "Overworld"), pull=REVIEW)}{FEED}
<div class="panel prompt" style="padding:6px 14px"><kbd class="key">E</kbd> Wear the box</div>
<div class="life"><div class="moods"><span class="mood hidden-mood">Nobody sees you</span></div>
<div class="health"><i class="lost" style="transform:scaleX(.82)"></i><i class="left" style="transform:scaleX(.64)"></i><span class="number outlined">64</span></div></div>
{CHAT}{RUNTIME}{GUNS}{NEW_LAW}""")

CHICKENS = 'Every gun shoots chickens. They look for somebody else to peck.<ul><li>A chicken can be shot down.</li></ul><p class="about">Wished for by Bean</p>'

page("law", "Make a wish", f"""{left(law(1, "Chicken guns", CHICKENS), law(3, "Overworld"))}{FEED}
<section class="panel law-dialog"><h2>One wish</h2>
<textarea rows="4" aria-label="Your wish">Night falls, and something with too many legs walks where nobody looks</textarea>
<div class="send"><p class="hint">It costs 100 points, and everybody has to live with it</p><button class="button sign signing" type="button"><i class="ink" style="transition:none;transform:scaleX(.55)"></i><span>Hold to sign</span></button></div>
<ul class="ideas">{idea("Turn this into a horror game")}{idea("Khoai Lang is the final boss, and all of us have to beat them")}{idea("Everything is made of blocks, like in that other game")}</ul></section>
{GUNS}{NEW_LAW}""")

def slab(side):
    teeth = [100 - (i % 2) * 5 - (i * 7 % 5) * .6 for i in range(23)]
    edge = ", ".join(f"{i / 22 * 100:.2f}% {t if side == 'up' else 100 - t:.2f}%" for i, t in enumerate(teeth))
    far = "0%" if side == "up" else "100%"
    return f'<i class="slab {side}" style="clip-path:polygon(0% {far}, {edge}, 100% {far})"></i>'

page("decree", "A new law", f"""<div role="status"><div class="decree">{slab("up")}{slab("down")}
<article class="rules"><ol class="old-rules"><li class="repealed"><b class="rule-id">1</b>Chicken guns</li><li><b class="rule-id">3</b>Overworld</li></ol>
<b class="number">4</b>
<div class="rule"><p class="kicker">A rule has been added</p><h2>Something walks</h2>
<p class="text">Night has fallen, and it only moves where nobody looks.</p>
<ol class="clauses"><li>Look at it, and it stands still.</li><li>Ten rockets kill it. Nobody has ten rockets.</li></ol>
<p class="signed">Wished for by <b>Bean</b>, who paid 100 points</p></div>
<div class="emblem"><img src="{emoji("👻")}" alt=""><span class="stamp">In force</span></div></article></div></div>""")

page("ping", "Ping", "".join(f'<div class="left-column" style="top:{y}px">{BOARD.replace(ping(24), p)}</div>'
    for y, p in ((16, ping(24)), (156, ping(112, "fair")), (296, ping(238, "bad")))))

page("death", "Dead", f"""{left()}{feed(("<b>Khoai Lang</b> mailed <b>Bean</b> a rocket", True))}
<div class="death"><div class="wasted"><span>Wasted</span></div>
<p class="verdict outlined">Khoai Lang mailed Bean a rocket</p>
<p class="back outlined">Your guns are in your grave. Back in <strong>2</strong></p></div>""")

page("no-server", "No server", """<div class="lost-connection"><h2 class="outlined">The server rage-quit</h2>
<p class="outlined">It happens to the best of us.</p><button class="button" type="button"><span>Try again</span></button></div>""")
