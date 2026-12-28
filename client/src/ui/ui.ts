import { pictureOf } from "../assets/looks";
import { type Laws, type PullRequest, PullRequestState } from "../game/laws";
import type { Frame } from "../game/match";
import type { Obituary, People } from "../game/people";
import type { Rules } from "../game/rules";
import { Banner } from "./banner";
import { Board } from "./board";
import { Death } from "./death";
import { el, setHidden } from "./dom";
import { Feed } from "./feed";
import { GunSlots } from "./gun-slots";
import { LawDesk } from "./law-desk";
import { Life } from "./life";
import { Menu, type Sound } from "./menu";
import { Prompt } from "./prompt";
import { RuntimeSlot } from "./runtime-slot";
import { alarmOf, gunName, tell } from "./words";
import "./ui.css";

export type UiOptions = {
  selfId: number;
  people: People;
  rules: Rules;
  laws: Laws;
  /** What a new law costs and taking one back, 0 if there are none. */
  lawCost: number;
  revertCost: number;
  sound: Sound;
  onPlay(name: string): void;
  onPropose(text: string): void;
  onRevert(law: number): void;
};

/** Everything in front of the world: the menu, the HUD and the death screen. */
export class Ui {
  readonly root: HTMLElement;
  private readonly selfId: number;
  private readonly people: People;
  private readonly menu: Menu;
  private readonly board: Board;
  private readonly feed = new Feed();
  private readonly life = new Life();
  private readonly laws: Laws;
  private readonly desk: LawDesk;
  private readonly guns: GunSlots;
  private readonly runtime = new RuntimeSlot();
  private readonly banner = new Banner();
  private readonly prompt: Prompt;
  private readonly death = new Death();
  private readonly hud: HTMLElement;

  constructor(options: UiOptions) {
    const { selfId, people, rules, laws, sound, onPlay } = options;
    this.selfId = selfId;
    this.laws = laws;
    this.prompt = new Prompt(laws);
    this.desk = new LawDesk(options);
    this.people = people;
    this.menu = new Menu(
      (name) => {
        document.body.classList.add("crosshair");
        onPlay(name);
      },
      sound,
      options.lawCost > 0,
    );
    this.board = new Board(selfId);
    this.guns = new GunSlots(rules, laws);
    this.hud = el(
      "div",
      { hidden: true },
      this.prompt.root,
      this.life.root,
      this.runtime.root,
      this.guns.root,
      this.desk.button,
    );
    this.root = el(
      "div.ui",
      {},
      el("div.left-column", {}, this.board.root, this.desk.summary, this.desk.progress),
      this.feed.root,
      this.hud,
      this.death.root,
      this.banner.root,
      this.desk.dialog,
      this.menu.root,
    );
    this.showPeople();
    this.desk.showLaws();
  }

  /**
   * Once it is on the page.
   *
   * @param plays whether the player is in the match already, after a lost connection
   */
  start(plays: boolean) {
    if (plays) {
      document.body.classList.add("crosshair");
      this.menu.leave();
    } else this.menu.focus();
  }

  draw(frame: Frame) {
    const { self } = frame;
    setHidden(this.hud, !self || self.health === 0);
    if (!self) return;
    this.death.show(self);
    this.desk.show(self);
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

  showLaws() {
    this.desk.showLaws();
  }

  /** How it goes with somebody's wish for a law. */
  follow(request: PullRequest) {
    this.desk.follow(request);
    if (request.state !== PullRequestState.Merged) return;
    const icon = this.laws.list.find(({ name }) => name === request.law)?.icon;
    this.banner.show({ title: request.law, text: "" }, icon && pictureOf(icon));
  }

  /** What some law wants everybody to know. */
  notice(text: string) {
    this.banner.show({ title: text, text: "" });
  }

  announce(obituary: Obituary) {
    const phrase = tell(
      obituary,
      (id) => this.people.nameOf(id),
      (gun) => gunName(gun, this.laws),
    );
    const { victim, killer } = obituary;
    this.feed.add(phrase, victim === this.selfId || killer === this.selfId);
    if (victim === this.selfId) this.death.explain(phrase);
  }
}
