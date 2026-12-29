import { type Law, type Laws, type PullRequest, PullRequestState } from "../game/laws";
import type { Frame } from "../game/match";
import type { Obituary, People } from "../game/people";
import type { Rules } from "../game/rules";
import { Banner } from "./banner";
import { Board } from "./board";
import { Chat } from "./chat";
import { Death } from "./death";
import { Decree } from "./decree";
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

const REMARK_MS = 9000; // longer than a line in the feed takes to read

export type UiOptions = {
  selfId: number;
  people: People;
  rules: Rules;
  laws: Laws;
  /** What a new law costs, 0 if there are none. */
  lawCost: number;
  sound: Sound;
  onPlay(name: string): void;
  onPropose(text: string): void;
  onSay(text: string): void;
};

/** Everything in front of the world: the menu, the HUD and the death screen. */
export class Ui {
  readonly root: HTMLElement;
  private readonly selfId: number;
  private readonly people: People;
  private readonly menu: Menu;
  private readonly board: Board;
  private readonly feed = new Feed();
  private readonly chat: Chat;
  private readonly life = new Life();
  private readonly laws: Laws;
  private readonly desk: LawDesk;
  private readonly guns: GunSlots;
  private readonly runtime = new RuntimeSlot();
  private readonly banner = new Banner();
  private readonly decree = new Decree();
  private readonly lawCost: number;
  private lawsBefore: Law[] = [];
  private lawsShown: Law[] = [];
  private readonly prompt: Prompt;
  private readonly death = new Death();
  private readonly hud: HTMLElement;

  constructor(options: UiOptions) {
    const { selfId, people, rules, laws, sound, onPlay } = options;
    this.selfId = selfId;
    this.laws = laws;
    this.lawCost = options.lawCost;
    this.prompt = new Prompt(laws);
    this.desk = new LawDesk(options);
    this.people = people;
    this.chat = new Chat(options.onSay);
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
      this.life.pain,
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
      this.chat.root,
      this.desk.dialog,
      this.decree.root,
      this.menu.root,
    );
    this.showPeople();
    this.desk.showLaws();
    this.lawsBefore = this.lawsShown = laws.list;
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

  /** @param roundTrip to the server, in milliseconds, if it is known yet */
  draw(frame: Frame, roundTrip: number | undefined) {
    const { self } = frame;
    this.board.ping.show(roundTrip, performance.now());
    setHidden(this.hud, !self || self.health === 0);
    this.chat.show(self);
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
    this.menu.show(this.people.count, this.people.ranking.length - this.people.count);
  }

  /** Something is about to happen to everybody. */
  warn(mischief: number, player: number) {
    const alarm = alarmOf(mischief, this.people.nameOf(player));
    if (alarm) this.banner.show(alarm);
  }

  showLaws() {
    const { list } = this.laws;
    const isNews = list.some(({ id }) => !this.lawsShown.some((law) => law.id === id));
    // A law that makes room for another is crossed out in the decree.
    for (const { id, name } of isNews ? [] : this.lawsShown) {
      if (list.some((law) => law.id === id)) continue;
      const end = [
        { text: `Law ${id}: `, name: false },
        { text: name, name: true },
        { text: " is over", name: false },
      ];
      this.feed.add(end, false, REMARK_MS);
    }
    this.lawsShown = list;
    this.desk.showLaws();
  }

  showStatus() {
    this.desk.showStatus();
  }

  /** How it goes with somebody's wish for a law. */
  follow(request: PullRequest) {
    this.desk.follow(request);
    const law = this.laws.list.find(({ name }) => name === request.law);
    if (request.state === PullRequestState.Enacting) this.decree.open();
    else if (request.state === PullRequestState.Merged && law) {
      const remark = [
        { text: "The Maintainer", name: true },
        { text: `: ${request.comment}`, name: false },
      ];
      const onEnd = () => this.feed.add(remark, false, REMARK_MS);
      this.decree.write({
        law,
        before: this.lawsBefore,
        after: this.laws.list,
        cost: this.lawCost,
        halted: request.halted,
        onEnd,
      });
    } else if (request.state === PullRequestState.Closed) this.decree.end();
    this.lawsBefore = this.laws.list;
  }

  /** What some law wants everybody to know. */
  notice(text: string) {
    this.banner.show({ title: text, text: "" });
  }

  /** Somebody said something. */
  hear(player: number, text: string) {
    this.chat.hear(this.people.nameOf(player), text);
  }

  announce(obituary: Obituary) {
    const phrase = tell(
      obituary,
      (id) => this.people.nameOf(id),
      (gun) => gunName(gun, this.laws),
    );
    const { victim, killer } = obituary;
    if (victim !== this.selfId) {
      const mine = killer === this.selfId;
      this.feed.add(mine ? [...phrase, { text: ` +${obituary.points}`, name: true }] : phrase, mine);
      return;
    }
    this.death.explain(phrase);
    if (killer !== victim) this.desk.blame(killer);
  }
}
