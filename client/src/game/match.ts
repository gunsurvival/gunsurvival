import { type Field, type Kind, type Numbered, Prediction, round, type Snapshot, Timeline } from "@gunsurvival/netcode";
import { type Bullet, type BulletRecord, Bullets, type Effect } from "./bullets";
import type { Input, Player, Rules } from "./rules";

/** Every kind of entity that the server sends: realtime in server/internal/match. */
export type Entities = { player: Player; bullet: BulletRecord };

/** What the server said about this room when the player joined. */
type Room = { player: number; tickRate: number; inputFields: Field[]; kinds: Kind[] };

/** What the player holds and points at. */
export type Controls = {
  readonly aim: number;
  /** Everything since the last call, so that a short click is never lost. */
  read(): Input;
};

export type Frame = {
  /** To send, with what was on screen at the time. */
  inputs: Numbered<Input>[];
  saw: number;
  /** The player's own character, dead or alive. Undefined for a moment after joining. */
  self: Player | undefined;
  /** Everyone alive, also the player. */
  players: Player[];
  bullets: Bullet[];
  effects: Effect[];
};

// A character that the server puts further away than this was moved on purpose.
const MAX_SLIDE = 200;
// Bullets do not run further ahead than this, whatever the connection.
const MAX_LEAD_TICKS = 40;

/** The world as this player sees it: their own character right now, everyone else slightly in the past. */
export class Match {
  readonly selfId: number;
  private readonly others: Timeline<Entities>;
  private readonly bullets: Bullets;
  private self: Prediction<Player, Input> | undefined;
  private newest = { tick: 0, inputSeq: 0 };
  private fired = false;

  constructor(
    private readonly room: Room,
    private readonly rules: Rules,
  ) {
    this.selfId = room.player;
    this.others = new Timeline(room.tickRate, room.kinds);
    this.bullets = new Bullets(rules, room.player);
  }

  receive(snapshot: Snapshot<Entities>, now: number) {
    this.others.push(snapshot, now);
    this.newest = snapshot;
    const own = snapshot.entities.player.find((p) => p.id === this.selfId);
    if (!own) return;
    this.self ??= this.predict(own, now);
    this.self.reconcile(own, snapshot.inputSeq, now);
  }

  /** Call once per drawn frame. */
  frame(now: number, controls: Controls): Frame {
    const seen = this.others.sample(now);
    const saw = this.others.tick;
    const players = (seen?.player ?? []).filter((p) => p.id !== this.selfId && p.health > 0);
    if (!this.self) return { inputs: [], saw, self: undefined, players, bullets: [], effects: [] };

    const inputs = this.self.advance(
      now,
      () => controls.read(),
      (seq, player) => {
        if (this.fired) this.bullets.fire(seq, player);
      },
    );
    // Aim follows the mouse at once, not once per tick.
    const self = { ...this.self.state(now), aim: controls.aim };
    if (self.health > 0) players.push(self);
    return {
      inputs,
      saw,
      self,
      players,
      ...this.bullets.frame(this.self.tick(now), seen?.bullet ?? [], saw, this.lead(now), players),
    };
  }

  /** How many ticks the player's own character is ahead of the world on screen. */
  private lead(now: number) {
    if (!this.self) return 0;
    // The server plays the inputs it has not reported yet one per tick from there on.
    const present = this.newest.tick + this.self.tick(now) - this.newest.inputSeq;
    return Math.max(0, Math.min(present - this.others.tick, MAX_LEAD_TICKS));
  }

  private predict(start: Player, now: number) {
    const { tickRate, inputFields } = this.room;
    return new Prediction<Player, Input>(
      {
        tickRate,
        step: (before, input) => {
          const { player, fired } = this.rules.step(before, input);
          this.fired = fired;
          return player;
        },
        round: (input) => round(inputFields, input),
        smooth: ["x", "y"],
        maxSlide: MAX_SLIDE,
      },
      start,
      now,
    );
  }
}
