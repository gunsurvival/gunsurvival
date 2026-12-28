import { el } from "./dom";
import type { Alarm } from "./words";

const SHOWN_MS = 5200;

/** Announces what is about to happen to everybody. */
export class Banner {
  readonly root = el("div", { role: "status" });
  private timer = 0;

  show({ title, text }: Alarm) {
    clearTimeout(this.timer);
    this.root.replaceChildren(el("div.banner", {}, el("h2.outlined", {}, title), el("p.outlined", {}, text)));
    this.timer = window.setTimeout(() => this.root.replaceChildren(), SHOWN_MS);
  }
}
