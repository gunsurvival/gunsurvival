import { BeastKind, Gun } from "../game/entities";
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

const drawn = new Map<string, string>();

/** The address of a picture, for an image on the page as well as for Pixi. */
export function pictureOf(look: string): string {
  if (look.startsWith("sprite:")) return sprites[look.slice("sprite:".length)] ?? pictures.bug;
  if (look.startsWith("pic:")) return `/pictures/${look.slice("pic:".length)}.png`;
  let url = drawn.get(look);
  if (!url) {
    url = write(look);
    drawn.set(look, url);
  }
  return url;
}

/** Emoji of animals and weapons look to the left, everything else here to the right. */
export function looksLeft(look: string): boolean {
  return !look.includes(":");
}

const TEXT_SIZE = 112;

function write(text: string): string {
  const canvas = document.createElement("canvas");
  const context = canvas.getContext("2d");
  if (!context) return pictures.bug;
  const font = `800 ${TEXT_SIZE}px "Baloo 2", "Noto Color Emoji", "Apple Color Emoji", "Segoe UI Emoji", sans-serif`;
  context.font = font;
  const size = context.measureText(text);
  const edge = 10;
  canvas.width = Math.ceil(Math.max(size.width, size.actualBoundingBoxRight + size.actualBoundingBoxLeft)) + 2 * edge;
  canvas.height = Math.ceil(size.actualBoundingBoxAscent + size.actualBoundingBoxDescent) + 2 * edge;
  context.font = font; // a new size resets it
  context.lineJoin = "round";
  context.lineWidth = 14;
  context.strokeStyle = "#20262b";
  context.fillStyle = "#fff4dd";
  const y = size.actualBoundingBoxAscent + edge;
  if (/[\p{L}\p{N}]/u.test(text)) context.strokeText(text, edge, y);
  context.fillText(text, edge, y);
  return canvas.toDataURL();
}
