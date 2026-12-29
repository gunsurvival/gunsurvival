import { BeastKind, Gun } from "../game/entities";
import { familiar, icons } from "./emoji";
import { beasts, guns, pictures } from "./pictures";

// Finds the picture for a look: see src/game/laws.ts.

/** The names are those of Sprites in server/internal/law. */
const sprites: Record<string, string | undefined> = {
  ...{ bandit: pictures.bandit, cop: pictures.cop, crate: pictures.crate, rock: pictures.rock, bush: pictures.bush },
  ...{ grave: pictures.grave, bug: pictures.bug },
  clown: beasts[BeastKind.Clown],
  gopher: beasts[BeastKind.Gopher],
  java: beasts[BeastKind.Cup],
  node: beasts[BeastKind.Package],
  crab: beasts[BeastKind.Crab],
  python: beasts[BeastKind.Snake],
  elephant: beasts[BeastKind.Elephant],
  pod: beasts[BeastKind.Pod],
  daemon: beasts[BeastKind.Daemon],
  crawler: beasts[BeastKind.Crawler],
  revolver: guns[Gun.Revolver],
  ak47: guns[Gun.AK47],
  shotgun: guns[Gun.Shotgun],
  awp: guns[Gun.AWP],
  uzi: guns[Gun.Uzi],
  gatling: guns[Gun.Gatling],
  bazooka: guns[Gun.Bazooka],
  paintgun: guns[Gun.PaintGun],
};

/** The kinds of guns by the names that looks use. */
export const gunSprites: Record<string, number> = {
  "sprite:revolver": Gun.Revolver,
  "sprite:ak47": Gun.AK47,
  "sprite:shotgun": Gun.Shotgun,
  "sprite:awp": Gun.AWP,
  "sprite:uzi": Gun.Uzi,
  "sprite:gatling": Gun.Gatling,
  "sprite:bazooka": Gun.Bazooka,
  "sprite:paintgun": Gun.PaintGun,
};

const files = import.meta.glob<string>("./icons/*.svg", { eager: true, query: "?url", import: "default" });

/** The addresses of pictures by what they stand for. */
const drawn = new Map<string, string>([
  ...byEmoji(icons, (name) => files[`./icons/${name}.svg`]),
  ...byEmoji(familiar, (name) => sprites[name]),
]);

function byEmoji(names: Record<string, string>, find: (name: string) => string | undefined): [string, string][] {
  return Object.entries(names).flatMap(([name, emoji]) =>
    [...emoji].map((one): [string, string] => [one, find(name) ?? pictures.bug]),
  );
}

/** What may follow an emoji and makes no difference here: colorful, male, female. */
const VARIANTS = /\uFE0F|\u200D[\u2640\u2642]/gu;

/** The address of a picture, for an image on the page as well as for Pixi. */
export function pictureOf(look: string): string {
  if (look.startsWith("sprite:")) return sprites[look.slice("sprite:".length)] ?? pictures.bug;
  if (look.startsWith("pic:")) return `/pictures/${look.slice("pic:".length)}.png`;
  const text = look.replace(VARIANTS, "");
  let url = drawn.get(text);
  if (!url) {
    url = write(look);
    drawn.set(text, url);
  }
  return url;
}

const ours = new Set(Object.values(familiar).join(""));

/** Emoji of animals and weapons look to the left, and so does what the maintainer draws. The game's own pictures look right. */
export function looksLeft(look: string): boolean {
  return !look.startsWith("sprite:") && !ours.has(look);
}

const TEXT_SIZE = 112;
const INK = "#20262b";

function write(text: string): string {
  const canvas = document.createElement("canvas");
  const context = canvas.getContext("2d");
  if (!context) return pictures.bug;
  const font = `800 ${TEXT_SIZE}px "Baloo 2", "Noto Color Emoji", "Apple Color Emoji", "Segoe UI Emoji", sans-serif`;
  context.font = font;
  const size = context.measureText(text);
  const edge = 14;
  canvas.width = Math.ceil(Math.max(size.width, size.actualBoundingBoxRight + size.actualBoundingBoxLeft)) + 2 * edge;
  canvas.height = Math.ceil(size.actualBoundingBoxAscent + size.actualBoundingBoxDescent) + 2 * edge;
  context.font = font; // a new size resets it
  context.lineJoin = "round";
  context.lineWidth = 14;
  context.strokeStyle = INK;
  context.fillStyle = "#fff4dd";
  const y = size.actualBoundingBoxAscent + edge;
  if (/[\p{L}\p{N}]/u.test(text)) {
    context.strokeText(text, edge, y);
    context.fillText(text, edge, y);
  } else {
    outline(context, () => context.fillText(text, edge, y));
  }
  return canvas.toDataURL();
}

/** An emoji has no line to draw around, but it has a shadow that can go to all sides. */
function outline(context: CanvasRenderingContext2D, draw: () => void) {
  const sides = 16;
  const width = 8;
  context.shadowColor = INK;
  for (let i = 0; i < sides; i++) {
    const angle = (i / sides) * 2 * Math.PI;
    context.shadowOffsetX = Math.cos(angle) * width;
    context.shadowOffsetY = Math.sin(angle) * width;
    draw();
  }
  context.shadowColor = "transparent";
  draw();
}
