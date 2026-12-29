import carregar from "./wasm/sim.js";

/** @type {import("./islands.js").IslandMount<"/arena.js">} */
export default async function (el, props, island) {
  const texto = el.querySelector("[data-estado]");
  const botao = el.querySelector("button");
  let sim;
  try {
    sim = await carregar();
  } catch {
    texto.textContent = "Seu navegador não executa WebAssembly.";
    return;
  }
  let estado = new Float32Array([0.5, 0.5, 0.9, -0.4]);
  texto.textContent = "Pronto.";
  botao.hidden = false;
  botao.addEventListener("click", async () => {
    const antes = Array.from(estado);
    for (let i = 0; i < 30; i++) estado = sim.passo(estado, 1); // já na tela
    const { estado: servidor } = await island.post(props.passo, { estado: antes, passos: 30 });
    const iguais = servidor.every((v, i) => Math.fround(v) === estado[i]);
    texto.textContent = iguais ? "O servidor confirmou." : "O servidor corrigiu.";
    estado = Float32Array.from(servidor);
  });
}
