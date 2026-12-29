// Ilha da tela cheia: desenha o que o worker calcula.
/** @type {import("/islands.d.ts").IslandMount<"/tela.js">} */
export default function (el, props, island) {
  const canvas = el.querySelector("canvas");
  const reserva = el.querySelector(".tela-reserva");
  const aviso = el.querySelector("[data-aviso]");
  const g = canvas?.getContext("2d");
  const falhou = (porque) => {
    canvas.hidden = true;
    reserva.hidden = false;
    aviso.textContent = porque;
  };
  if (!g) return falhou("Seu navegador não consegue desenhar esta página.");

  const sim = new Worker(props.worker, { type: "module" });
  island.signal.addEventListener("abort", () => sim.terminate());
  sim.onerror = () => falhou("A simulação não iniciou neste navegador.");
  sim.onmessage = ({ data }) => {
    if (data.erro) return falhou("Seu navegador não executa WebAssembly.");
    if (canvas.hidden) {
      canvas.hidden = false;
      reserva.hidden = true;
      el.dataset.isolada = String(crossOriginIsolated && data.isolada);
    }
    canvas.width = innerWidth;
    canvas.height = innerHeight;
    g.fillStyle = getComputedStyle(el).color;
    g.beginPath();
    g.arc(data.x % canvas.width, canvas.height / 2, 12, 0, 2 * Math.PI);
    g.fill();
  };
  sim.postMessage(props.wasm);
}
