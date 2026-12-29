import { BoxGeometry, Mesh, MeshStandardMaterial, AmbientLight, PerspectiveCamera, Scene, WebGLRenderer } from "three";
import { carregar } from "./modelo";
import type { IslandMount } from "../../public/islands.js";

const mount: IslandMount<"/islands/cena.js"> = (el, props, island) => {
  const canvas = el.querySelector("canvas")!;
  const estado = el.querySelector<HTMLElement>("[data-estado]")!;
  const botao = el.querySelector("button")!;

  let renderer: WebGLRenderer;
  try {
    renderer = new WebGLRenderer({ canvas, antialias: true });
  } catch {
    estado.textContent = "Seu navegador não tem aceleração gráfica.";
    canvas.hidden = true;
    return;
  }
  const cena = new Scene();
  const camera = new PerspectiveCamera(50, canvas.width / canvas.height, 0.1, 100);
  camera.position.z = 3;
  const cubo = new Mesh(new BoxGeometry(), new MeshStandardMaterial({ color: props.cor }));
  cena.add(cubo, new AmbientLight(0xffffff, 1));

  renderer.setAnimationLoop((t) => {
    cubo.rotation.set(t / 1000, t / 1400, 0);
    renderer.render(cena, camera);
  });
  island.signal.addEventListener("abort", () => {
    renderer.setAnimationLoop(null);
    renderer.dispose();
  });
  estado.textContent = "Desenhando.";
  // O modelo aponta para a geometria e a textura por caminho relativo;
  // island.assetURL dá a cada uma o endereço com versão.
  carregar(island.asset("/modelos/piramide.gltf"), island.assetURL).then((modelo) => {
    modelo.position.x = 1.6;
    cubo.position.x = -0.9;
    cena.add(modelo);
    el.dataset.modelo = "pronto";
  });
  botao.hidden = false;
  botao.addEventListener("click", async () => {
    // Só quem pede baixa: este import vira um pedaço à parte.
    const { iluminar } = await import("./luz");
    iluminar(cena);
    botao.hidden = true;
    estado.textContent = "Com luz.";
  });
};

export default mount;
