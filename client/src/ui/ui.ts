import type { Frame } from "../game/match";
import type { Obituary, People } from "../game/people";
import type { Rules } from "../game/rules";
import { Banner } from "./banner";
import { Board } from "./board";
import { Death } from "./death";
import { el, setHidden } from "./dom";
import { Feed } from "./feed";
import { GunSlots } from "./gun-slots";
import { Life } from "./life";
import { Menu, type Sound } from "./menu";
import { Prompt } from "./prompt";
import { RuntimeSlot } from "./runtime-slot";
import { alarmOf, tell } from "./words";
import "./ui.css";

export type UiOptions = { selfId: number; people: People; rules: Rules; sound: Sound; onPlay(name: string): void };

/** Everything in front of the world: the menu, the HUD and the death screen. */
export class Ui {
  readonly root: HTMLElement;
  private readonly selfId: number;
  private readonly people: People;
  private readonly menu: Menu;
  private readonly board: Board;
  private readonly feed = new Feed();
  private readonly life = new Life();
  private readonly guns: GunSlots;
  private readonly runtime = new RuntimeSlot();
  private readonly banner = new Banner();
  private readonly prompt = new Prompt();
  private readonly death = new Death();
  private readonly hud: HTMLElement;

  constructor({ selfId, people, rules, sound, onPlay }: UiOptions) {
    this.selfId = selfId;
    this.people = people;
    this.menu = new Menu((name) => {
      document.body.classList.add("crosshair");
      onPlay(name);
    }, sound);
    this.board = new Board(selfId);
    this.guns = new GunSlots((gun) => rules.reloadTicks(gun));
    this.hud = el("div", { hidden: true }, this.prompt.root, this.life.root, this.runtime.root, this.guns.root);
    this.root = el(
      "div.ui",
      {},
      this.board.root,
      this.feed.root,
      this.hud,
      this.banner.root,
      this.death.root,
      this.menu.root,
    );
    this.showPeople();
  }

  /** Once it is on the page. */
  start() {
    this.menu.focus();
  }

  draw(frame: Frame) {
    const { self } = frame;
    setHidden(this.hud, !self || self.health === 0);
    if (!self) return;
    this.death.show(self);
    if (self.health === 0) return;
    this.life.show(self);
    this.guns.show(self);
    this.runtime.show(self);
    this.prompt.show(frame);
  }

  showPeople() {
    this.board.show(this.people);
    setHidden(this.board.root, this.people.ranking.length === 0);
    this.menu.show(this.people.ranking.length);
  }

  /** Something is about to happen to everybody. */
  warn(mischief: number, player: number) {
    const alarm = alarmOf(mischief, this.people.nameOf(player));
    if (alarm) this.banner.show(alarm);
  }

  announce(obituary: Obituary) {
    const phrase = tell(obituary, (id) => this.people.nameOf(id));
    const { victim, killer } = obituary;
    this.feed.add(phrase, victim === this.selfId || killer === this.selfId);
    if (victim === this.selfId) this.death.explain(phrase);
  }
}
