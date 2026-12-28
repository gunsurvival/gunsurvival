import { el } from "./dom";
import "./ui.css";

const RETRY_MS = 1500;

type Health = "up" | "full" | "down";

/**
 * Instead of everything else.
 *
 * @param joined whether they were in, and may have a seat that waits for them
 */
export function noServer(joined: boolean, askHealth: () => Promise<Health>): HTMLElement {
  const title = el("h2.outlined", {}, joined ? "The server rage-quit" : "Nobody opens the door");
  const text = el(
    "p.outlined",
    {},
    joined ? "It happens to the best of us." : "The server is asleep, or your internet is.",
  );
  // The seat waits for a while, so most players are back before they have read this.
  const ask = async () => {
    const health = await askHealth();
    if (health === "full") {
      title.textContent = "503 Forest Unavailable";
      text.textContent = "It is full. You get in as soon as somebody leaves.";
    }
    return health;
  };
  const retrying = setInterval(async () => {
    const health = await ask();
    if (health === "down" || (health === "full" && !joined)) return;
    clearInterval(retrying);
    location.reload();
  }, RETRY_MS);
  if (!joined) void ask();
  const retry = el("button.button", { type: "button" }, el("span", {}, "Try again"));
  retry.addEventListener("click", () => location.reload());
  return el("div.ui", {}, el("div.lost-connection", { role: "alert" }, title, text, retry));
}
