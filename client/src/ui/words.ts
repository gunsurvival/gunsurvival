import { Gun, Mischief, Runtime } from "../game/entities";
import type { Laws } from "../game/laws";
import { Cause, type Obituary } from "../game/people";

// Everything the game says, in one place. It never takes a death seriously.

/** The menu says one of these. */
export const splashes = [
  "Trust no crate.",
  "The bushes are full. Try a rock.",
  "30% of all graves are being indexed.",
  "It was lag. It is always lag.",
  "Some crates have legs. Do not ask.",
  "The clown only wants to paint. That is the problem.",
  "Bullets bounce. So does karma.",
  "Press T for tactical gas.",
  "A daemon never dies. You do.",
  "You are the main character. So is everybody else.",
  "Wear a box. Become a box.",
  "Made with real gunpowder and no plan.",
  "Works on my machine.",
  "It is not a bug, it is a python.",
  "Now with 40% fewer null pointers.",
  "This forest is in production.",
  "99.9% uptime. You are the 0.1%.",
  "Never deploy on a Friday.",
  "Rewrite it in Rust. Or it will rewrite you.",
];

/** What somebody could wish for. */
export const wishes = [
  "Every gun shoots chickens",
  "Take all guns away. Fists only",
  "Whoever kills somebody becomes twice as large",
  "The floor is ice and the wind blows to the left",
  "One of us is a zombie, and it is contagious",
  "My shotgun should look like a banana",
  "Every 20 seconds everybody swaps places",
  "A giant duck hunts whoever has the most kills",
];

/** On graves. As many as Epitaphs in server/internal/game/grave.go. */
export const epitaphs = [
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
  "Tried to pet the daemon",
  "Skill issue",
  "Buried with the good gun",
  "404: player not found",
  "Forgot to press R",
  "The bush was a lie",
  "Low battery",
  "Be right back",
  "Disallow: /",
  "It worked on my machine",
  "// TODO: survive",
  "Exited with code 1",
  "Merged without review",
  "Undefined is not a function",
  "Segmentation fault",
  "Deprecated since v2",
  "Out of memory, and luck",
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
  [Gun.Revolver]: [
    "{killer} out-cowboyed {victim}",
    "{killer} gave {victim} six reasons to leave",
    "{killer} closed {victim} as won't fix",
  ],
  [Gun.AK47]: [
    "{killer} perforated {victim}",
    "{killer} pressed W and held fire at {victim}",
    "{killer} force-pushed {victim}",
  ],
  [Gun.Shotgun]: [
    "{killer} turned {victim} into confetti",
    "{killer} asked {victim} for a hug",
    "{killer} squashed {victim} into one commit",
  ],
  [Gun.AWP]: [
    "{killer} deleted {victim} from far away",
    "{victim} stood still for {killer}",
    "{killer} sent {victim} to /dev/null",
  ],
  [Gun.Uzi]: [
    "{killer} sprayed and {victim} prayed",
    "{killer} hit {victim} by accident, forty times",
    "{killer} ran a load test on {victim}",
  ],
  [Gun.Gatling]: [
    "{killer} watered {victim} with lead",
    "{victim} heard {killer} and stayed anyway",
    "{victim} was rate limited by {killer}",
  ],
  [Gun.Bazooka]: [
    "{killer} mailed {victim} a rocket",
    "{victim} was in the blast radius of {killer}'s ego",
    "{killer} deployed straight to {victim}",
  ],
  [Gun.PaintGun]: ["{killer} painted {victim} to death", "{victim} died of modern art by {killer}"],
};

const alone: Record<number, string[]> = {
  [Cause.Bullet]: ["{victim} shot {victim}. Bold"],
  [Cause.Ricochet]: ["{victim} lost a duel against a rock", "{victim}'s bullet came back home"],
  [Cause.Blast]: ["{victim} held the rocket the wrong way round", "{victim} rocket-jumped into the afterlife"],
  [Cause.Daemon]: ["{victim} was killed by a background process", "{victim} forgot that daemons bite"],
  [Cause.Crawler]: ["{victim} disturbed the wrong grave", "{victim} was crawled, indexed and archived"],
  [Cause.Clown]: ["{victim} died laughing", "{victim} was painted to death by a professional"],
  [Cause.Crab]: ["{victim} lost an argument with the borrow checker", "{victim} was not Send, nor Sync"],
  [Cause.Python]: ["{victim} forgot about significant whitespace", "{victim} was swallowed whole, with batteries"],
  [Cause.Elephant]: ["{victim} said PHP was dead", "{victim} was trampled by legacy code"],
  [Cause.Pod]: ["{victim} was evicted by the scheduler", "{victim} exceeded the memory limit"],
  [Cause.Sky]: ["{victim} was on call this Friday", "{victim} is why nobody deploys on Fridays"],
};

const byLaw = ["{victim} was killed by {what}", "{what} happened to {victim}", "{victim} did not read about {what}"];
const byNewGun = ["{killer} used {what} on {victim}", "{victim} met {killer}'s {what}"];

const bounced = ["{killer} called the bank shot on {victim}", "{killer}, a rock and {victim} walked into a bar"];

export type RuntimeWords = { name: string; does: string /** Has something for the power key. */; power: boolean };

const runtimeWords: Record<number, RuntimeWords> = {
  [Runtime.Go]: { name: "Go", does: "send a goroutine that looks like you", power: true },
  [Runtime.Java]: { name: "Java", does: "Coffee. You run faster", power: false },
  [Runtime.Node]: { name: "Node", does: "npm install one crate", power: true },
  [Runtime.Python]: { name: "Python", does: "You slither: no bush gives you away", power: false },
  [Runtime.Rust]: { name: "Rust", does: "Memory safe. Hurts a third less", power: false },
  [Runtime.PHP]: { name: "PHP", does: "You are not dead. Once", power: false },
};

const noRuntime: RuntimeWords = { name: "no runtime", does: "", power: false };

export function runtimeOf(runtime: number): RuntimeWords {
  return runtimeWords[runtime] ?? noRuntime;
}

export type Alarm = { title: string; text: string };

const alarms: Record<number, Alarm> = {
  [Mischief.NpmInstall]: { title: "npm install", text: "added 1,482 crates. 9 of them have legs" },
  [Mischief.StandUp]: { title: "Daily stand-up", text: "The whole team is here. It is all clowns" },
  [Mischief.OnCall]: { title: "You are on call", text: "The daemons have been paged" },
  [Mischief.FridayDeploy]: { title: "Deploy on a Friday", text: "What could go wrong? Look at the ground" },
  [Mischief.Docker]: { title: "docker compose up", text: "Everybody runs in a container now" },
  [Mischief.KubectlApply]: { title: "kubectl apply", text: "3 replicas. Killing one is not enough" },
  [Mischief.DarkMode]: { title: "Dark mode", text: "Everybody asked for it" },
  [Mischief.StopTheWorld]: { title: "Garbage collection", text: "The world stops. Rust does not notice" },
  [Mischief.Sudo]: { title: "sudo", text: "{who} is root now. This incident was reported" },
  [Mischief.DropTable]: { title: "DROP TABLE guns", text: "Somebody did not sanitize their inputs" },
  [Mischief.MergeConflict]: { title: "Merge conflict", text: "You will be where somebody else was" },
};

/** @param who did it, if anybody */
export function alarmOf(mischief: number, who: string): Alarm | undefined {
  const alarm = alarms[mischief];
  return alarm && { ...alarm, text: alarm.text.replace("{who}", who) };
}

export type Phrase = { text: string; name: boolean }[];

/** What happened, in pieces, so that names can stand out. */
export function tell(obituary: Obituary, nameOf: (id: number) => string, gunNameOf: (gun: number) => string): Phrase {
  const { victim, killer, cause, gun, dethroned } = obituary;
  const byItself = killer === 0 || killer === victim;
  const ofLaw = cause === Cause.Law || cause === Cause.Creature;
  const lines = ofLaw
    ? byItself
      ? byLaw
      : byNewGun
    : byItself
      ? alone[cause]
      : cause === Cause.Ricochet
        ? bounced
        : (byGun[gun] ?? byNewGun);
  const what = ofLaw ? obituary.what || "the law" : gunNameOf(gun);
  const line = `${pick(lines ?? ["{victim} is no more"])}${dethroned ? ". The crown is free!" : ""}`;
  const names: Record<string, string> = { "{victim}": nameOf(victim), "{killer}": nameOf(killer), "{what}": what };
  return line
    .split(/(\{victim\}|\{killer\}|\{what\})/)
    .filter((part) => part !== "")
    .map((part) => ({ text: names[part] ?? part, name: part in names }));
}

export function epitaph(index: number): string {
  return epitaphs[index % epitaphs.length] ?? "";
}

export function gunName(gun: number, laws: Laws): string {
  return gunNames[gun] ?? laws.gun(gun)?.name ?? "Fists";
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
