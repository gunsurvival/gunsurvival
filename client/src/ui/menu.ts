import { pictures } from "../assets/pictures";
import { el, setText } from "./dom";
import { pick, splashes } from "./words";

const NAME_KEY = "name";
export const MAX_NAME = 16; // maxNameLength in server/internal/match/name.go
// Now and then the button does not want to be pressed. Once, and never with the keyboard.
const COWARDLY_BUTTONS = 0.2;
const COWARDICE_MS = 1100;

const keys: [keys: string[], what: string][] = [
  [["W", "A", "S", "D"], "run"],
  [["Click"], "shoot"],
  [["R"], "reload"],
  [["Q"], "other gun"],
  [["E"], "take"],
  [["F"], "runtime"],
  [["T"], "regret"],
];

const lawKey: (typeof keys)[number] = [["L"], "make a wish"];

export type Sound = { readonly on: boolean; toggle(): void };

/** One screen in front of the match that is being played. */
export class Menu {
  private readonly bandit = el("img", { src: pictures.bandit, alt: "" });
  private readonly name = el("input", {
    ...{ "aria-label": "Your name", placeholder: "Name, or don't" },
    ...{ maxlength: String(MAX_NAME), autocomplete: "off", spellcheck: "false", value: savedName() },
  });
  private readonly crowd = el("span");
  readonly root: HTMLElement;

  constructor(onPlay: (name: string) => void, sound: Sound, hasLaws: boolean) {
    const play = el("button.button", { type: "submit" }, el("span", {}, "Play"));
    if (Math.random() < COWARDLY_BUTTONS) play.addEventListener("pointerenter", (e) => flee(play, e), { once: true });
    const form = el("form.enter", {}, this.name, play);
    form.addEventListener("submit", (e) => {
      e.preventDefault();
      saveName(this.name.value);
      this.leave();
      onPlay(this.name.value);
    });

    const mute = el("button", { type: "button" }, soundLabel(sound));
    mute.addEventListener("click", () => {
      sound.toggle();
      mute.textContent = soundLabel(sound);
    });
    // AGPL section 13: players must be able to get the source.
    const source = el("a", { href: "https://github.com/gunsurvival/gunsurvival" }, "Source (AGPL-3.0)");

    this.root = el(
      "main.menu",
      {},
      el(
        "h1.logo",
        { "aria-label": "Gun Survival" },
        this.bandit,
        el("span", {}, el("span", {}, "Gun"), el("span.second", {}, "Survival")),
      ),
      el("p.splash.outlined", {}, pick(splashes)),
      form,
      el(
        "ul.keys.outlined",
        {},
        ...(hasLaws ? [...keys, lawKey] : keys).map(([names, what]) =>
          el("li", {}, ...names.map((name) => el("kbd.key", {}, name)), what),
        ),
      ),
      el("div.corner.left.outlined", {}, this.crowd),
      el("div.corner.right.outlined", {}, mute, source),
    );
    window.addEventListener("pointermove", this.look);
  }

  focus() {
    this.name.focus();
    this.name.select();
  }

  /** @param players how many are in the match */
  show(players: number, bots: number) {
    setText(
      this.crowd,
      players === 0
        ? bots > 0
          ? "Only background processes in there"
          : "Nobody is in there. Suspicious."
        : players === 1
          ? "1 lonely idiot in there right now"
          : `${players} idiots in there right now`,
    );
  }

  /** Lets the player into the match. */
  leave() {
    window.removeEventListener("pointermove", this.look);
    this.name.blur();
    this.root.classList.add("leaving");
    this.root.inert = true;
    setTimeout(() => this.root.remove(), 250);
  }

  /** The bandit looks at the cursor. */
  private readonly look = ({ clientX, clientY }: PointerEvent) => {
    const { left, top, width, height } = this.bandit.getBoundingClientRect();
    const angle = Math.atan2(clientY - top - height / 2, clientX - left - width / 2);
    this.bandit.style.rotate = `${angle}rad`;
  };
}

function flee(button: HTMLElement, { pointerType }: PointerEvent) {
  if (pointerType !== "mouse") return;
  const label = button.querySelector("span");
  button.style.translate = `${Math.random() < 0.5 ? 90 : 170}px ${Math.random() < 0.5 ? 96 : -96}px`;
  if (label) label.textContent = "Nope";
  setTimeout(() => {
    button.style.translate = "";
    if (label) label.textContent = "Fine";
  }, COWARDICE_MS);
}

const soundLabel = ({ on }: Sound) => (on ? "Sound: on" : "Sound: off");

// The browser can refuse to store anything, which only costs typing the name again.
function savedName(): string {
  try {
    return localStorage.getItem(NAME_KEY) ?? "";
  } catch {
    return "";
  }
}

function saveName(name: string) {
  try {
    localStorage.setItem(NAME_KEY, name);
  } catch {}
}
