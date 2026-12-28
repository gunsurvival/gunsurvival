/** One line of the list of who plays. */
export type Person = { id: number; name: string; kills: number; streak: number; bot: boolean };

export type Roster = { entries: Person[]; leader: number };

/** Somebody died. The numbers are those of proto/gunsurvival/v1/game.proto. */
export type Obituary = {
  victim: number;
  killer: number;
  cause: number;
  gun: number;
  dethroned: boolean;
  what: string;
  /** What the killer got for it. */
  points: number;
};

export const Cause = {
  Bullet: 1,
  Ricochet: 2,
  Blast: 3,
  Daemon: 4,
  Crawler: 5,
  Clown: 6,
  Crab: 7,
  Python: 8,
  Elephant: 9,
  Sky: 10,
  Pod: 11,
  Creature: 12,
  Law: 13,
} as const;

/** Everybody who plays, and the names of those who left: their graves are still there. */
export class People {
  /** Best first. */
  ranking: Person[] = [];
  leader = 0;
  private readonly names = new Map<number, string>();

  update({ entries, leader }: Roster) {
    this.leader = leader;
    this.ranking = entries.toSorted((a, b) => b.kills - a.kills || a.id - b.id);
    for (const { id, name } of entries) this.names.set(id, name);
  }

  /** How many of them are somebody. */
  get count(): number {
    return this.ranking.filter(({ bot }) => !bot).length;
  }

  nameOf(id: number): string {
    return this.names.get(id) ?? "Somebody";
  }
}
