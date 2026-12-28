import type { Laws } from "../game/laws";
import type { People } from "../game/people";
import { gunName, pick } from "./words";

/** A wish that somebody only has to click. */
export type Idea = { icon: string; text: string };

const FRESH_MS = 5 * 60_000; // as long as the law that they answer
const SHOWN = 3;

type Two = [icon: string, english: string, vietnamese: string];

const general: Two[] = [
  ["🐔", "Every gun shoots chickens", "Súng nào cũng bắn ra gà"],
  ["👊", "No guns. Fists only", "Cấm súng, đấm nhau thôi"],
  ["🧊", "The floor is ice", "Mặt đất trơn như băng"],
  ["🙃", "Turn the screen upside down", "Lộn ngược màn hình"],
  ["🧟", "One of us is a zombie. It spreads", "Có một zombie, chạm là lây"],
  ["🦆", "A giant duck hunts the leader", "Vịt khổng lồ săn người top 1"],
  ["💣", "Hot potato: pass on the bomb", "Chuyền bom, hết giờ là nổ"],
  ["🌑", "Somebody turned the lights off", "Tắt điện cả bản đồ"],
  ["🐜", "Everybody is tiny and fast", "Ai cũng tí hon và chạy nhanh"],
  ["🔁", "We all swap places every 20 seconds", "Cứ 20 giây là đổi chỗ cả phòng"],
  ["🎈", "Whoever gets hit grows", "Trúng đạn là phình to"],
  ["🩸", "Kills heal", "Giết người thì hồi máu"],
  ["🌪️", "The wind blows to the left", "Gió thổi ai cũng dạt sang trái"],
  ["🎯", "Any hit kills, whoever shoots", "Ai bắn trúng ai cũng chết ngay"],
  ["🐌", "Bullets are slow as snails", "Đạn bay chậm như ốc sên"],
  ["👻", "Stand still and nobody sees you", "Đứng yên là tàng hình"],
  ["🕺", "Whoever stands still explodes", "Đứng yên quá lâu là nổ"],
  ["🍌", "Banana peels all over the map", "Vỏ chuối trơn khắp bản đồ"],
  ["📦", "It rains crates", "Mưa thùng đồ"],
  ["🌋", "The floor is lava now and then", "Lâu lâu mặt đất hoá dung nham"],
];

const aboutMe: Two[] = [
  ["👑", "{me} is a giant with 300 health", "{me} to gấp đôi, có 300 máu"],
  ["🍌", "My {gun} looks like a banana", "{gun} của tôi thành quả chuối"],
  ["🐝", "Bees follow {me} and sting the others", "Ong bay theo {me}, đốt người khác"],
  ["🛸", "{me} can teleport with F", "{me} bấm F để dịch chuyển"],
];

const aboutRival: Two[] = [
  ["🤡", "{rival} is a clown now", "{rival} biến thành chú hề"],
  ["🐢", "{rival} walks like a turtle", "{rival} đi chậm như rùa"],
  ["🫧", "The gun of {rival} blows bubbles", "Súng của {rival} thổi bong bóng"],
  ["🚨", "Everybody sees where {rival} is", "Ai cũng thấy {rival} ở đâu"],
  ["🐷", "{rival} oinks wherever they go", "{rival} đi đâu cũng kêu ụt ịt"],
];

/** Comes up with laws for one player: about them, whom they have a score to settle with, and what is new. */
export class Ideas {
  /** Who killed the player last, 0 for nobody. */
  rival = 0;
  private answers: (Idea & { until: number })[] = [];
  private readonly vietnamese = navigator.language.startsWith("vi");

  constructor(
    private readonly selfId: number,
    private readonly people: People,
    private readonly laws: Laws,
  ) {}

  /** What the maintainer thinks of next. */
  learn(ideas: Idea[]) {
    const until = performance.now() + FRESH_MS;
    this.answers = [...ideas.map((idea) => ({ ...idea, until })), ...this.answers].slice(0, 12);
  }

  /** @param gun in their hands */
  some(gun: number): Idea[] {
    const now = performance.now();
    this.answers = this.answers.filter(({ until }) => until > now);
    const rival = this.nameOfRival();
    const personal = pick(rival && Math.random() < 0.65 ? aboutRival : aboutMe);
    const names: Record<string, string> = {
      "{me}": this.people.nameOf(this.selfId),
      "{rival}": rival,
      "{gun}": gunName(gun, this.laws),
    };
    const idea = ([icon, english, vietnamese]: Two): Idea => ({
      icon,
      text: (this.vietnamese ? vietnamese : english).replace(/\{\w+\}/g, (name) => names[name] ?? ""),
    });
    const seen = new Set(this.laws.list.map(({ icon }) => icon));
    const rest = [...shuffled(this.answers).slice(0, 1), ...shuffled(general).map(idea)];
    const chosen: Idea[] = [];
    for (const { icon, text } of [idea(personal), ...rest]) {
      if (chosen.length < SHOWN && !seen.has(icon)) {
        seen.add(icon);
        chosen.push({ icon, text });
      }
    }
    return chosen;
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
