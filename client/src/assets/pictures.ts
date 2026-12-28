import { Gun } from "../game/entities";
import ak47 from "./sprites/ak47.png";
import awp from "./sprites/awp.png";
import bandit from "./sprites/bandit.png";
import bazooka from "./sprites/bazooka.png";
import bush from "./sprites/bush.png";
import clown from "./sprites/clown.png";
import cop from "./sprites/cop.png";
import crate from "./sprites/crate.png";
import crateEmpty from "./sprites/crate-empty.png";
import gatling from "./sprites/gatling.png";
import grave from "./sprites/grave.png";
import gravel1 from "./sprites/gravel1.png";
import gravel2 from "./sprites/gravel2.png";
import gravel3 from "./sprites/gravel3.png";
import paintGun from "./sprites/paint-gun.png";
import plant1 from "./sprites/plant1.png";
import plant2 from "./sprites/plant2.png";
import plant3 from "./sprites/plant3.png";
import revolver from "./sprites/revolver.png";
import rock from "./sprites/rock.png";
import shotgun from "./sprites/shotgun.png";
import spider from "./sprites/spider.png";
import uzi from "./sprites/uzi.png";
import wolf from "./sprites/wolf.png";

// Where the pictures are, for the world as well as the user interface.

/** Bandit is how players see themselves. Everybody else is a cop. */
export const pictures = { bandit, cop, rock, bush, crate, crateEmpty, grave, clown, spider, wolf };

/** By kind of gun. */
export const guns: Record<number, string> = {
  [Gun.Revolver]: revolver,
  [Gun.AK47]: ak47,
  [Gun.Shotgun]: shotgun,
  [Gun.AWP]: awp,
  [Gun.Uzi]: uzi,
  [Gun.Gatling]: gatling,
  [Gun.Bazooka]: bazooka,
  [Gun.PaintGun]: paintGun,
};

/** What lies on the ground and means nothing. */
export const litter = [gravel1, gravel2, gravel3, plant1, plant2, plant3];
