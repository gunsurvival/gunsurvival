import { runtimes } from "../assets/pictures";
import { Runtime, type Self } from "../game/entities";
import { TICKS_PER_SECOND } from "../game/rules";
import { el, setClass, setHidden, setText } from "./dom";
import { runtimeOf } from "./words";

/** The programming language that the player has installed. */
export class RuntimeSlot {
  private readonly picture = el("img", { alt: "" });
  private readonly name = el("strong");
  private readonly key = el("kbd.key", {}, "F");
  private readonly text = el("span");
  readonly root = el("div.runtime", { hidden: true }, this.picture, el("div", {}, this.name, this.key, this.text));
  private runtime: number = Runtime.None;

  show({ runtime, cooldown }: Self) {
    const { name, does, power } = runtimeOf(runtime);
    if (runtime !== this.runtime) {
      this.runtime = runtime;
      setHidden(this.root, runtime === Runtime.None);
      this.picture.src = runtimes[runtime] ?? "";
      setText(this.name, name);
      setHidden(this.key, !power);
    }
    setText(this.text, cooldown > 0 ? `again in ${Math.ceil(cooldown / TICKS_PER_SECOND)}` : does);
    setClass(this.root, "tired", cooldown > 0);
  }
}
