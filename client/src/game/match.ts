import type { Input, Rules } from "./move";
import { type NumberedInput, Prediction } from "./prediction";
import { type Pose, Timeline } from "./timeline";

type Snapshot = { tick: number; inputSeq: number; players: Pose[] };

/** The world as this player sees it: their own character right now, everyone else slightly in the past. */
export class Match {
  private readonly others: Timeline;
  private self: Prediction | undefined;

  constructor(
    readonly selfId: number,
    private readonly rules: Rules,
  ) {
    this.others = new Timeline(rules.tickRate);
  }

  receive(snapshot: Snapshot, now: number) {
    this.others.push(snapshot, now);
    const own = snapshot.players.find((p) => p.id === this.selfId);
    if (!own) return;
    this.self ??= new Prediction(this.rules, own, now);
    this.self.reconcile(own, snapshot.inputSeq, now);
  }

  /** Call once per drawn frame. Returns what to send and what to draw. */
  frame(now: number, read: () => Input): { inputs: NumberedInput[]; players: Pose[] } {
    const players = this.others.sample(now).filter((p) => p.id !== this.selfId);
    if (!this.self) return { inputs: [], players };
    const inputs = this.self.advance(now, read);
    players.push({ id: this.selfId, ...this.self.position(now), aim: read().aim });
    return { inputs, players };
  }
}
