import type { People, Person } from "../game/people";
import { el } from "./dom";
import { Ping } from "./ping";

const SHOWN = 3;
const CROWN =
  '<svg viewBox="0 0 34 26" role="img" aria-label="Leader"><path d="M4 23 2 5l9 7 6-10 6 10 9-7-2 18z" fill="#ffd23f" stroke="#20262b" stroke-width="3" stroke-linejoin="round"/></svg>';

/** The best players, and one's own place below them. */
export class Board {
  private readonly list = el("ol");
  readonly ping = new Ping();
  readonly root = el(
    "section.panel.board",
    {},
    el("header", {}, el("h2", {}, "Most wanted"), this.ping.root),
    this.list,
  );

  constructor(private readonly selfId: number) {}

  show({ ranking, leader }: People) {
    const top = ranking.slice(0, SHOWN);
    const own = ranking.findIndex(({ id }) => id === this.selfId);
    const self = ranking[own];
    this.list.replaceChildren(
      ...top.map((person, i) => this.line(person, i + 1, leader)),
      ...(self && own >= SHOWN ? [this.line(self, own + 1, leader)] : []),
    );
  }

  private line({ id, name, kills, bot }: Person, place: number, leader: number) {
    const rank = el("span", {}, String(place));
    if (id === leader) rank.innerHTML = CROWN;
    return el(
      id === this.selfId ? "li.me" : "li",
      {},
      rank,
      el(bot ? "span.who.bot" : "span.who", {}, name),
      el("span", {}, String(kills)),
    );
  }
}
