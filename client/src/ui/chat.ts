import type { Self } from "../game/entities";
import { el, setClass, setHidden } from "./dom";
import { phraseNodes } from "./phrase";

/** How long a line stays, here and above the head of whoever said it. */
export const CHAT_SECONDS = 8;
const MAX_LINE = 100; // maxLine in server/internal/match/chat.go
const KEPT = 30;

/** What players say to everybody. Old lines are out of sight until somebody wants to write. */
export class Chat {
  private readonly lines = el("ol", { role: "log", "aria-label": "Chat" });
  private readonly text = el("input", {
    ...{ "aria-label": "Say something", placeholder: "Say it to everybody", enterkeyhint: "send" },
    ...{ maxlength: String(MAX_LINE), autocomplete: "off", spellcheck: "false" },
  });
  private readonly form = el("form", { hidden: true }, this.text);
  readonly root = el("section.chat", {}, this.lines, this.form);
  private plays = false;

  constructor(onSay: (text: string) => void) {
    this.form.addEventListener("submit", (e) => {
      e.preventDefault();
      const text = this.text.value.trim();
      this.text.value = "";
      this.close();
      if (text) onSay(text);
    });
    this.text.addEventListener("keydown", (e) => {
      if (e.code === "Escape" && !e.isComposing) this.close();
    });
    // A click into the world is meant for the gun. What was written stays for the next time.
    this.text.addEventListener("blur", () => this.close());
    window.addEventListener("keydown", (e) => {
      if (e.key !== "Enter" || e.repeat || e.ctrlKey || e.metaKey || e.altKey) return;
      // Anywhere else the key belongs to a button or a text.
      if (!this.plays || e.target !== document.body) return;
      e.preventDefault(); // or it sends the empty line at once
      this.open();
    });
  }

  /** The dead may talk too. */
  show(self: Self | undefined) {
    this.plays = self !== undefined;
  }

  hear(name: string, text: string) {
    const phrase = [
      { text: name, name: true },
      { text: ` ${text}`, name: false },
    ];
    const line = el("li", {}, el("span", {}, ...phraseNodes(phrase)));
    this.lines.append(line);
    while (this.lines.childElementCount > KEPT) this.lines.firstElementChild?.remove();
    this.lines.scrollTop = this.lines.scrollHeight;
    setTimeout(() => line.classList.add("old"), CHAT_SECONDS * 1000);
  }

  private open() {
    setHidden(this.form, false);
    setClass(this.root, "open", true);
    this.lines.scrollTop = this.lines.scrollHeight;
    this.text.focus();
  }

  private close() {
    if (this.form.hidden) return;
    setHidden(this.form, true);
    this.text.blur(); // at once: being hidden takes the focus away only with the next frame
    setClass(this.root, "open", false);
    this.lines.scrollTop = this.lines.scrollHeight;
  }
}
