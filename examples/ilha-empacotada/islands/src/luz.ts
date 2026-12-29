import { DirectionalLight, type Scene } from "three";

/** Uma luz lateral, carregada só quando alguém pede. */
export function iluminar(cena: Scene): void {
  const luz = new DirectionalLight(0xffffff, 3);
  luz.position.set(2, 3, 4);
  cena.add(luz);
}
