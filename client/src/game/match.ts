import { type Field, type Kind, type Numbered, Prediction, round, type Snapshot, Timeline } from "@gunsurvival/netcode";
import { type Input, move, type Rules } from "./move";

/** A player as drawn. The names are those of the fields in server/internal/match. */
export type Pose = { id: number; x: number; y: number; aim: number };

/** Every kind of entity that the server sends. */
export type Entities = { player: Pose };

/** What the server said about this room when the player joined. */
type Room = { player: number; tickRate: number; inputFields: Field[]; kinds: Kind[] };

// A character that the server puts further away than this was moved on purpose.
const MAX_SLIDE = 200;

/** The world as this player sees it: their own character right now, everyone else slightly in the past. */
export class Match {
  readonly selfId: number;
  private readonly others: Timeline<Entities>;
  private self: Prediction<Pose, Input> | undefined;

  constructor(
    private readonly room: Room,
    private readonly rules: Rules,
  ) {
    this.selfId = room.player;
    this.others = new Timeline(room.tickRate, room.kinds);
  }

  receive(snapshot: Snapshot<Entities>, now: number) {
    this.others.push(snapshot, now);
    const own = snapshot.entities.player.find((p) => p.id === this.selfId);
    if (!own) return;
    this.self ??= this.predict(own, now);
    this.self.reconcile(own, snapshot.inputSeq, now);
  }

  /** Call once per drawn frame. Returns what to send and what to draw. */
  frame(now: number, read: () => Input): { inputs: Numbered<Input>[]; players: Pose[] } {
    const players = (this.others.sample(now)?.player ?? []).filter((p) => p.id !== this.selfId);
    if (!this.self) return { inputs: [], players };
    const inputs = this.self.advance(now, read);
    // Aim follows the mouse at once, not once per tick.
    players.push({ ...this.self.state(now), aim: read().aim });
    return { inputs, players };
  }

  private predict(start: Pose, now: number) {
    const { tickRate, inputFields } = this.room;
    return new Prediction<Pose, Input>(
      {
        tickRate,
        step: (pose, input) => ({ id: pose.id, aim: input.aim, ...move(pose, input, this.rules) }),
        round: (input) => round(inputFields, input),
        smooth: ["x", "y"],
        maxSlide: MAX_SLIDE,
      },
      start,
      now,
    );
  }
}
