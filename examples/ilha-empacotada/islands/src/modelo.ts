import { LoadingManager, type Group } from "three";
import { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";

/** Carrega um .gltf; url dá o endereço de cada arquivo que ele pede. */
export async function carregar(caminho: string, url: (u: string) => string): Promise<Group> {
  const gerente = new LoadingManager();
  gerente.setURLModifier(url);
  return (await new GLTFLoader(gerente).loadAsync(caminho)).scene;
}
