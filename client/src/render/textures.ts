import { Assets, type Texture } from "pixi.js";
import { beasts, guns, litter, pictures, runtimes } from "../assets/pictures";

export type Textures = Awaited<ReturnType<typeof loadTextures>>;

export async function loadTextures() {
  const load = (url: string) => Assets.load<Texture>(url);
  const all = async <Key extends string | number>(urls: Record<Key, string>) =>
    Object.fromEntries(
      await Promise.all(Object.entries<string>(urls).map(async ([key, url]) => [key, await load(url)])),
    ) as Record<Key, Texture>;
  const [named, gunTextures, beastTextures, runtimeTextures, litterTextures] = await Promise.all([
    all(pictures),
    all(guns),
    all(beasts),
    all(runtimes),
    Promise.all(litter.map(load)),
  ]);
  return { ...named, guns: gunTextures, beasts: beastTextures, runtimes: runtimeTextures, litter: litterTextures };
}
