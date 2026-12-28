import { BeastKind, Gun, Runtime } from "../game/entities";
import ak47 from "./sprites/ak47.png";
import awp from "./sprites/awp.png";
import bandit from "./sprites/bandit.png";
import bazooka from "./sprites/bazooka.png";
import bug from "./sprites/bug.svg";
import bush from "./sprites/bush.png";
import clown from "./sprites/clown.png";
import cop from "./sprites/cop.png";
import crab from "./sprites/crab.svg";
import crate from "./sprites/crate.png";
import crateEmpty from "./sprites/crate-empty.png";
import crawler from "./sprites/crawler.svg";
import daemon from "./sprites/daemon.svg";
import elephant from "./sprites/elephant.svg";
import gatling from "./sprites/gatling.png";
import gopher from "./sprites/gopher.svg";
import grave from "./sprites/grave.png";
import gravel1 from "./sprites/gravel1.png";
import gravel2 from "./sprites/gravel2.png";
import gravel3 from "./sprites/gravel3.png";
import java from "./sprites/java.svg";
import node from "./sprites/node.svg";
import paintGun from "./sprites/paint-gun.png";
import plant1 from "./sprites/plant1.png";
import plant2 from "./sprites/plant2.png";
import plant3 from "./sprites/plant3.png";
import pod from "./sprites/pod.svg";
import python from "./sprites/python.svg";
import revolver from "./sprites/revolver.png";
import rock from "./sprites/rock.png";
import shotgun from "./sprites/shotgun.png";
import uzi from "./sprites/uzi.png";

// Where the pictures are, for the world as well as the user interface.

/** Bandit is how players see themselves. Everybody else is a cop. */
export const pictures = { bandit, cop, rock, bush, crate, crateEmpty, grave, bug };

/** By kind of creature. */
export const beasts: Record<number, string> = {
  [BeastKind.Daemon]: daemon,
  [BeastKind.Crawler]: crawler,
  [BeastKind.Clown]: clown,
  [BeastKind.Runaway]: crate,
  [BeastKind.Gopher]: gopher,
  [BeastKind.Goroutine]: gopher,
  [BeastKind.Cup]: java,
  [BeastKind.Package]: node,
  [BeastKind.Crab]: crab,
  [BeastKind.Snake]: python,
  [BeastKind.Elephant]: elephant,
  [BeastKind.Pod]: pod,
  [BeastKind.Bug]: bug,
};

/** By runtime. */
export const runtimes: Record<number, string> = {
  [Runtime.Go]: gopher,
  [Runtime.Java]: java,
  [Runtime.Node]: node,
  [Runtime.Python]: python,
  [Runtime.Rust]: crab,
  [Runtime.PHP]: elephant,
};

/** By kind of gun, from the side: for the HUD and for those on the ground. */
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
