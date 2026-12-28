import { guns } from "../assets/pictures";
import { Gun, type Self } from "../game/entities";
import { el, setClass, setHidden, setStyle, setText } from "./dom";
import { gunName } from "./words";

/** The two guns that a player can carry. */
export class GunSlots {
  private readonly slots = [new Slot(1), new Slot(2)] as const;
  readonly root = el("div.guns", {}, ...this.slots.map(({ root }) => root));

  /** @param reloadTicks how long a gun takes to reload */
  constructor(private readonly reloadTicks: (gun: number) => number) {}

  show(self: Self) {
    const { slot, wait, reloading, gun0, loaded0, spare0, gun1, loaded1, spare1 } = self;
    const held = slot === 0 ? gun0 : gun1;
    const reloaded = reloading ? 1 - wait / this.reloadTicks(held) : 0;
    this.slots[0].show(gun0, loaded0, spare0, slot === 0, reloaded);
    this.slots[1].show(gun1, loaded1, spare1, slot === 1, reloaded);
  }
}

class Slot {
  private readonly picture = el("img", { alt: "" });
  private readonly loaded = document.createTextNode("");
  private readonly spare = el("small");
  private readonly ammo = el("span.ammo", {}, this.loaded, " ", this.spare);
  private readonly progress = el("i.reloading");
  readonly root: HTMLElement;
  private gun = -1;

  constructor(key: number) {
    this.root = el("div.slot", {}, this.progress, el("span.slot-key", {}, String(key)), this.picture, this.ammo);
  }

  /** @param reloaded how much of the reloading is done, from 0 to 1 */
  show(gun: number, loaded: number, spare: number, held: boolean, reloaded: number) {
    if (gun !== this.gun) {
      this.gun = gun;
      this.picture.src = guns[gun] ?? "";
      this.picture.alt = gunName(gun);
    }
    setHidden(this.picture, gun === Gun.None);
    setHidden(this.ammo, gun === Gun.None);
    if (this.loaded.data !== String(loaded)) this.loaded.data = String(loaded);
    setText(this.spare, gun === Gun.Revolver ? "∞" : `/ ${spare}`);
    setClass(this.root, "held", held);
    setClass(this.root, "dry", loaded === 0);
    setStyle(this.progress, "transform", `scaleY(${held ? reloaded.toFixed(3) : 0})`);
  }
}
