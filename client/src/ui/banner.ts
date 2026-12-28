import { el } from "./dom";
import type { Alarm } from "./words";

const SHOWN_MS = 5200;

/** Announces what is about to happen to everybody. */
export class Banner {
  readonly root = el("div", { role: "status" });
  private timer = 0;

  /** @param picture the address of one */
  show({ title, text }: Alarm, picture = "") {
    clearTimeout(this.timer);
    this.root.replaceChildren(
      el(
        "div.banner",
        {},
        el("h2.outlined", {}, ...(picture ? [el("img.emblem", { src: picture, alt: "" })] : []), title),
        el("p.outlined", {}, text),
      ),
    );
    this.timer = window.setTimeout(() => this.root.replaceChildren(), SHOWN_MS);
  }
}
