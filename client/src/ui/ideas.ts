import type { Laws } from "../game/laws";
import type { People } from "../game/people";
import { gunName, pick } from "./words";

const FRESH_MS = 5 * 60_000; // as long as the law that they answer
const SHOWN = 3;

type Two = [english: string, vietnamese: string];

/** A law costs a hundred points, so each of these is worth a whole game. */
const general: Two[] = [
  ["Make it Minecraft", "Biến game thành Minecraft"],
  ["One of us is a zombie, and it spreads", "Có một zombie trong chúng ta, chạm là lây"],
  [
    "No guns any more. Fists, and arrows for whoever finds a bow",
    "Hết súng. Chỉ còn nắm đấm, ai nhặt được cung thì bắn",
  ],
  ["The floor is lava, except where there is a rock", "Mặt đất là dung nham, chỉ đứng gần đá mới sống"],
  ["The map gets smaller and smaller, the last one wins", "Bản đồ thu nhỏ dần, ai còn lại cuối cùng thì thắng"],
  ["Hot potato: somebody has the bomb", "Chuyền bom: đang có người ôm bom"],
  ["A kraken lives in the bushes", "Có thuỷ quái sống trong bụi cây"],
  ["Night falls, and only the shots give light", "Đêm xuống, chỉ có lửa súng soi đường"],
  ["Two teams and a flag", "Hai đội, một lá cờ"],
  ["The dead come back as ghosts and haunt their killer", "Chết thành ma, về ám kẻ giết mình"],
  ["Whoever leads is hunted by a giant duck", "Ai dẫn đầu bị vịt khổng lồ săn"],
  ["We are all snakes and grow with every kill", "Ai cũng là rắn, giết người thì dài ra"],
  ["Football. The crates are the ball", "Đá bóng, bóng là cái thùng gỗ"],
  ["Every bullet is a boomerang", "Viên đạn nào cũng là boomerang"],
  ["Stop when the light is red, or else", "Đèn đỏ mà còn chạy là chết"],
  ["Rain that heals, thunder that does not", "Mưa thì hồi máu, sét thì không"],
];

const aboutMe: Two[] = [
  ["{me} is the final boss: huge, slow and hard to kill", "{me} là trùm cuối: to, chậm, khó giết"],
  ["{me} has a pack of wolves", "{me} có một bầy sói đi theo"],
  ["{me} can go back three seconds in time with F", "{me} bấm F để quay ngược ba giây"],
  ["The {gun} of {me} is legendary", "{gun} của {me} là vũ khí huyền thoại"],
];

const aboutRival: Two[] = [
  ["There is a bounty on {rival}", "Treo thưởng cho ai hạ được {rival}"],
  ["{rival} is a chicken until somebody avenges me", "{rival} là con gà cho tới khi có người trả thù cho tôi"],
  ["{rival} is cursed: whoever stands close gets hurt", "{rival} bị nguyền, ai đứng gần cũng đau"],
  ["{rival} drags a ball and chain", "{rival} phải kéo theo cục tạ"],
];

/** Comes up with laws for one player: about them, whom they have a score to settle with, and what is new. */
export class Ideas {
  /** Who killed the player last, 0 for nobody. */
  rival = 0;
  private answers: { text: string; until: number }[] = [];
  private readonly vietnamese = navigator.language.startsWith("vi");

  constructor(
    private readonly selfId: number,
    private readonly people: People,
    private readonly laws: Laws,
  ) {}

  /** What the maintainer thinks of next. */
  learn(ideas: string[]) {
    const until = performance.now() + FRESH_MS;
    this.answers = [...ideas.map((text) => ({ text, until })), ...this.answers].slice(0, 12);
  }

  /** @param gun in their hands */
  some(gun: number): string[] {
    const now = performance.now();
    this.answers = this.answers.filter(({ until }) => until > now);
    const rival = this.nameOfRival();
    const personal = pick(rival && Math.random() < 0.65 ? aboutRival : aboutMe);
    const names: Record<string, string> = {
      "{me}": this.people.nameOf(this.selfId),
      "{rival}": rival,
      "{gun}": gunName(gun, this.laws),
    };
    const idea = ([english, vietnamese]: Two) =>
      (this.vietnamese ? vietnamese : english).replace(/\{\w+\}/g, (name) => names[name] ?? "");
    const answer = shuffled(this.answers).slice(0, 1);
    return [idea(personal), ...answer.map(({ text }) => text), ...shuffled(general).map(idea)].slice(0, SHOWN);
  }

  private nameOfRival(): string {
    const others = this.people.ranking.filter(({ id }) => id !== this.selfId);
    return (others.find(({ id }) => id === this.rival) ?? others[0])?.name ?? "";
  }
}

function shuffled<T>(all: T[]): T[] {
  return all
    .map((item) => ({ item, at: Math.random() }))
    .sort((a, b) => a.at - b.at)
    .map(({ item }) => item);
}
