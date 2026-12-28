import { Assets, type Texture } from "pixi.js";
import { Gun } from "../game/entities";
import ak47 from "./sprites/ak47.png";
import awp from "./sprites/awp.png";
import box from "./sprites/box.png";
import boxEmpty from "./sprites/box-empty.png";
import bullet from "./sprites/bullet.png";
import bush from "./sprites/bush.png";
import clown from "./sprites/clown.png";
import counterTerrorist from "./sprites/counter-terrorist.png";
import gatling from "./sprites/gatling.png";
import grave from "./sprites/grave.png";
import gravel1 from "./sprites/gravel1.png";
import gravel2 from "./sprites/gravel2.png";
import gravel3 from "./sprites/gravel3.png";
import leaf1 from "./sprites/leaf1.png";
import leaf2 from "./sprites/leaf2.png";
import leaf3 from "./sprites/leaf3.png";
import paintBullet from "./sprites/paint-bullet.png";
import paintGun from "./sprites/paint-gun.png";
import revolver from "./sprites/revolver.png";
import rock from "./sprites/rock.png";
import rocket from "./sprites/rocket.png";
import rpg from "./sprites/rpg.png";
import shotgun from "./sprites/shotgun.png";
import spider from "./sprites/spider.png";
import terrorist from "./sprites/terrorist.png";
import uzi from "./sprites/uzi.png";
import wolf from "./sprites/wolf.png";

/** Where each gun's picture is, also for the HUD. */
export const gunUrls: Record<number, string> = {
  [Gun.Revolver]: revolver,
  [Gun.AK47]: ak47,
  [Gun.Shotgun]: shotgun,
  [Gun.AWP]: awp,
  [Gun.Uzi]: uzi,
  [Gun.Gatling]: gatling,
  [Gun.Bazooka]: rpg,
  [Gun.PaintGun]: paintGun,
};

const single = {
  ...{ self: terrorist, enemy: counterTerrorist, bullet, paintBullet, rocket, rock, bush, box, boxEmpty, grave },
  ...{ clown, spider, wolf },
};

export type Textures = Awaited<ReturnType<typeof loadTextures>>;

export async function loadTextures() {
  const load = (url: string) => Assets.load<Texture>(url);
  const all = async <Key extends string>(urls: Record<Key, string>) =>
    Object.fromEntries(
      await Promise.all(Object.entries<string>(urls).map(async ([key, url]) => [key, await load(url)])),
    ) as Record<Key, Texture>;
  const [named, guns, litter] = await Promise.all([
    all(single),
    all(gunUrls),
    Promise.all([gravel1, gravel2, gravel3, leaf1, leaf2, leaf3].map(load)),
  ]);
  return { ...named, guns: guns as Record<number, Texture>, litter };
}
