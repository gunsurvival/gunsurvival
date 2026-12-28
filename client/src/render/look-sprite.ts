import { Assets, Sprite, type Texture } from "pixi.js";
import { looksLeft, pictureOf } from "../assets/looks";

/** A picture that laws may change at any time. */
export class LookSprite extends Sprite {
  private look: string | undefined;
  private side = 0;
  private mirrored = 1;

  constructor() {
    super({ anchor: 0.5 });
  }

  /**
   * @param look what to show, or "" for the usual texture
   * @param side how long its longer side is
   */
  dress(look: string, side: number, usual?: Texture) {
    if (look === this.look && side === this.side) return;
    const changed = look !== this.look;
    this.look = look;
    this.side = side;
    this.mirrored = look !== "" && looksLeft(look) ? -1 : 1;
    if (!changed) this.fit();
    else if (look === "") {
      if (usual) this.wear(usual);
    } else {
      const src = pictureOf(look);
      Assets.load<Texture>({ src, parser: /\.svg|^data:image\/svg/.test(src) ? "svg" : "texture" })
        .then((texture) => {
          if (this.look === look && !this.destroyed && texture) this.wear(texture);
        })
        // Then it looks as before.
        .catch(() => {});
    }
  }

  /** Lets it look to where an angle points, without standing on its head. */
  face(angle: number) {
    const left = Math.cos(angle) < 0;
    this.scale.x = Math.abs(this.scale.x) * this.mirrored * (left ? -1 : 1);
  }

  /** The same inside of something that is turned by that angle already. */
  upright(angle: number) {
    const left = Math.cos(angle) < 0;
    this.scale.x = Math.abs(this.scale.x) * this.mirrored;
    this.scale.y = Math.abs(this.scale.y) * (left ? -1 : 1);
  }

  private wear(texture: Texture) {
    this.texture = texture;
    this.fit();
  }

  private fit() {
    const scale = this.side / Math.max(1, this.texture.width, this.texture.height);
    this.scale.set(scale * this.mirrored, scale);
  }
}
