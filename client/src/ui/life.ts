import type { Self } from "../game/entities";
import { el, setClass, setHidden, setStyle, setText } from "./dom";

const LOW = 0.3;
const PAIN_MS = 420;

type Mood = { style: string; text: string; when(self: Self): boolean };

// What changes how safe the player is.
const moods: Mood[] = [
  { style: "crowned", text: "You are root. Everybody knows where", when: (s) => s.root > 0 },
  { style: "crowned", text: "You have a wish. Everybody knows where", when: (s) => s.wanted === 1 },
  { style: "crowned", text: "You accepted cookies. Everybody tracks you", when: (s) => s.tracked === 1 },
  { style: "painted", text: "Stop the world. Garbage is being collected", when: (s) => s.frozen === 1 },
  { style: "boxed", text: "There is a bug on your screen. Shoot it", when: (s) => s.bugged === 1 },
  { style: "safe", text: "Nothing can hurt you. Yet", when: (s) => s.protected === 1 },
  { style: "hidden-mood", text: "Nobody sees you", when: (s) => s.hidden === 1 && s.boxed === 0 },
  { style: "hidden-mood", text: "You are a crate now", when: (s) => s.hidden === 1 && s.boxed === 1 },
  { style: "boxed", text: "Stand still, crates do not walk", when: (s) => s.hidden === 0 && s.boxed === 1 },
  { style: "painted", text: "Painted. No bush will hide you", when: (s) => s.painted === 1 },
  { style: "crowned", text: "Crowned. The daemons know where you are", when: (s) => s.crowned === 1 },
];

/** Health, and the state the player is in. */
export class Life {
  private readonly moods = moods.map((mood) => ({
    when: mood.when,
    element: el(`span.mood.${mood.style}`, { hidden: true }, mood.text),
  }));
  private readonly lost = el("i.lost");
  private readonly left = el("i.left");
  private readonly number = el("span.number.outlined");
  private readonly bar = el("div.health", {}, this.lost, this.left, this.number);
  /** Red around the screen for a moment. */
  readonly pain = el("i.pain");
  private health = 0;
  readonly root = el("div.life", {}, el("div.moods", {}, ...this.moods.map(({ element }) => element)), this.bar);

  show(self: Self) {
    if (self.health < this.health) {
      const strength = Math.min(1, 0.35 + (this.health - self.health) / 60);
      this.pain.animate({ opacity: [strength, 0] }, { duration: PAIN_MS, easing: "ease-out" });
    }
    this.health = self.health;
    const share = Math.min(1, self.health / self.maxHealth);
    const scale = `scaleX(${share})`;
    setStyle(this.left, "transform", scale);
    setStyle(this.lost, "transform", scale);
    setText(this.number, String(self.health));
    setClass(this.bar, "low", share <= LOW);
    for (const { element, when } of this.moods) setHidden(element, !when(self));
  }
}
