import { runtimes } from "../assets/pictures";
import { Runtime, type Self } from "../game/entities";
import { TICKS_PER_SECOND } from "../game/rules";
import { el, setClass, setHidden, setText } from "./dom";
import { runtimeOf } from "./words";

const EXPLAINED_MS = 7000;

/** The programming language that the player has installed. */
export class RuntimeSlot {
  private readonly picture = el("img", { alt: "" });
  private readonly name = el("strong");
  private readonly key = el("kbd.key", {}, "F");
  private readonly text = el("span.does");
  readonly root = el("div.runtime", { hidden: true }, this.picture, el("div", {}, this.name, this.key, this.text));
  private runtime: number = Runtime.None;
  private explaining = 0;

  show({ runtime, cooldown }: Self) {
    const { name, does, power } = runtimeOf(runtime);
    if (runtime !== this.runtime) {
      this.runtime = runtime;
      setHidden(this.root, runtime === Runtime.None);
      this.picture.src = runtimes[runtime] ?? "";
      setText(this.name, name);
      setHidden(this.key, !power);
      // Once is enough to learn what it does. After that it only takes up room.
      this.root.classList.add("new");
      clearTimeout(this.explaining);
      this.explaining = window.setTimeout(() => this.root.classList.remove("new"), EXPLAINED_MS);
    }
    setText(this.text, cooldown > 0 ? `${Math.ceil(cooldown / TICKS_PER_SECOND)} s` : does);
    setClass(this.root, "tired", cooldown > 0);
  }
}
