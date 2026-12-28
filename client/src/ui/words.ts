import { Gun } from "../game/entities";
import { Cause, type Obituary } from "../game/people";

// Everything the game says, in one place. It never takes a death seriously.

/** The menu says one of these. */
export const splashes = [
  "Trust no crate.",
  "The bushes are full. Try a rock.",
  "Now with 30% more spiders in your grave.",
  "It was lag. It is always lag.",
  "Some crates have legs. Do not ask.",
  "The clown only wants to paint. That is the problem.",
  "Bullets bounce. So does karma.",
  "Press T for tactical gas.",
  "Wolves love winners. They taste of victory.",
  "You are the main character. So is everybody else.",
  "Wear a box. Become a box.",
  "Made with real gunpowder and no plan.",
];

/** On graves. As many as Epitaphs in server/internal/game/grave.go. */
const epitaphs = [
  "Reloaded at a bad time",
  "Thought it was a crate",
  "Was winning, honest",
  "It was lag",
  "Peeked once too often",
  "Hugged a rock. Rock won",
  "Brought a revolver to a bazooka fight",
  "AFK forever",
  "Told you I was ill",
  "One more kill, they said",
  "Died as they lived: lost",
  "Loot me gently",
  "Here lies free ammo",
  "Never saw it coming",
  "Saw it coming. Stood still",
  "Tried to pet the wolf",
  "Skill issue",
  "Buried with the good gun",
  "404: player not found",
  "Forgot to press R",
  "The bush was a lie",
  "Low battery",
  "Be right back",
  "Do not open. Spiders",
];

const gunNames: Record<number, string> = {
  [Gun.Revolver]: "Revolver",
  [Gun.AK47]: "AK-47",
  [Gun.Shotgun]: "Shotgun",
  [Gun.AWP]: "AWP",
  [Gun.Uzi]: "Uzi",
  [Gun.Gatling]: "Gatling",
  [Gun.Bazooka]: "Bazooka",
  [Gun.PaintGun]: "Paint gun",
};

const byGun: Record<number, string[]> = {
  [Gun.Revolver]: ["{killer} out-cowboyed {victim}", "{killer} gave {victim} six reasons to leave"],
  [Gun.AK47]: ["{killer} perforated {victim}", "{killer} pressed W and held fire at {victim}"],
  [Gun.Shotgun]: ["{killer} turned {victim} into confetti", "{killer} asked {victim} for a hug"],
  [Gun.AWP]: ["{killer} deleted {victim} from far away", "{victim} stood still for {killer}"],
  [Gun.Uzi]: ["{killer} sprayed and {victim} prayed", "{killer} hit {victim} by accident, forty times"],
  [Gun.Gatling]: ["{killer} watered {victim} with lead", "{victim} heard {killer} and stayed anyway"],
  [Gun.Bazooka]: ["{killer} mailed {victim} a rocket", "{victim} was in the blast radius of {killer}'s ego"],
  [Gun.PaintGun]: ["{killer} painted {victim} to death", "{victim} died of modern art by {killer}"],
};

const alone: Record<number, string[]> = {
  [Cause.Bullet]: ["{victim} shot {victim}. Bold"],
  [Cause.Ricochet]: ["{victim} lost a duel against a rock", "{victim}'s bullet came back home"],
  [Cause.Blast]: ["{victim} held the rocket the wrong way round", "{victim} rocket-jumped into the afterlife"],
  [Cause.Wolf]: ["{victim} was a good boy's dinner", "{victim} tried to pet the wolf"],
  [Cause.Spider]: ["{victim} disturbed the wrong grave", "{victim} has spiders now"],
  [Cause.Clown]: ["{victim} died laughing", "{victim} was painted to death by a professional"],
};

const bounced = ["{killer} called the bank shot on {victim}", "{killer}, a rock and {victim} walked into a bar"];

export type Phrase = { text: string; name: boolean }[];

/** What happened, in pieces, so that names can stand out. */
export function tell(obituary: Obituary, nameOf: (id: number) => string): Phrase {
  const { victim, killer, cause, gun, dethroned } = obituary;
  const lines = killer === 0 || killer === victim ? alone[cause] : cause === Cause.Ricochet ? bounced : byGun[gun];
  const line = `${pick(lines ?? ["{victim} is no more"])}${dethroned ? ". The crown is free!" : ""}`;
  const names: Record<string, string> = { "{victim}": nameOf(victim), "{killer}": nameOf(killer) };
  return line
    .split(/(\{victim\}|\{killer\})/)
    .filter((part) => part !== "")
    .map((part) => ({ text: names[part] ?? part, name: part in names }));
}

export function epitaph(index: number): string {
  return epitaphs[index % epitaphs.length] ?? "";
}

export function gunName(gun: number): string {
  return gunNames[gun] ?? "Fists";
}

export function pick<T>(from: readonly T[]): T {
  return from[Math.floor(Math.random() * from.length)] as T;
}

/** While waiting to come back. */
export const consolations = [
  "Your things are in your grave. Back in",
  "Nobody saw that. Everybody saw that. Back in",
  "The good news: the revolver is free. Back in",
  "Think about what you did. Back in",
  "Somebody is already looting you. Back in",
];
