import { Assets, type Texture } from "pixi.js";
import bulletUrl from "./sprites/bullet.png";
import counterTerroristUrl from "./sprites/counter-terrorist.png";
import gravel1Url from "./sprites/gravel1.png";
import gravel2Url from "./sprites/gravel2.png";
import gravel3Url from "./sprites/gravel3.png";
import leaf1Url from "./sprites/leaf1.png";
import leaf2Url from "./sprites/leaf2.png";
import leaf3Url from "./sprites/leaf3.png";
import revolverUrl from "./sprites/revolver.png";
import rockUrl from "./sprites/rock.png";
import terroristUrl from "./sprites/terrorist.png";

export type Textures = Awaited<ReturnType<typeof loadTextures>>;

export async function loadTextures() {
  const load = (url: string) => Assets.load<Texture>(url);
  const [self, enemy, revolver, bullet, rock, ...litter] = await Promise.all([
    load(terroristUrl),
    load(counterTerroristUrl),
    load(revolverUrl),
    load(bulletUrl),
    load(rockUrl),
    ...[gravel1Url, gravel2Url, gravel3Url, leaf1Url, leaf2Url, leaf3Url].map(load),
  ]);
  return { self, enemy, revolver, bullet, rock, litter };
}
