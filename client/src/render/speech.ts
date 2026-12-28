import { Container, Graphics, Text } from "pixi.js";
import type { Point } from "../game/rules";
import { OUTLINE } from "./palette";

const ABOVE = 86;
const WIDEST = 260;

/** What somebody says, for as long as they are there. The keys say who. */
export class Speech {
  readonly root = new Container();
  private readonly bubbles = new Map<string, { view: Container; left: number }>();

  say(who: string, text: string, milliseconds: number) {
    this.end(who);
    const words = new Text({
      text,
      style: {
        ...{ fontFamily: "Baloo 2, sans-serif", fontSize: 18, fontWeight: "700", fill: OUTLINE, align: "center" },
        ...{ wordWrap: true, wordWrapWidth: WIDEST, breakWords: true },
      },
      anchor: { x: 0.5, y: 1 },
    });
    const width = words.width + 26;
    const height = words.height + 12;
    words.y = -6;
    const view = new Container();
    view.addChild(
      new Graphics()
        .roundRect(-width / 2, -height, width, height, 12)
        .fill(0xfff4dd)
        .stroke({ width: 4, color: OUTLINE })
        .poly([-9, -2, 9, -2, 0, 13])
        .fill(0xfff4dd),
      words,
    );
    view.visible = false;
    this.root.addChild(view);
    this.bubbles.set(who, { view, left: milliseconds });
  }

  /** @param speakers where everybody is, by who they are */
  update(speakers: Map<string, Point & { size: number }>, elapsed: number) {
    for (const [who, bubble] of this.bubbles) {
      bubble.left -= elapsed;
      const at = speakers.get(who);
      if (bubble.left <= 0) this.end(who);
      else {
        bubble.view.visible = at !== undefined;
        if (at) bubble.view.position.set(at.x, at.y - (ABOVE * at.size) / 100);
      }
    }
  }

  private end(who: string) {
    this.bubbles.get(who)?.view.destroy({ children: true });
    this.bubbles.delete(who);
  }
}
