// Ilha da arena: desenha o quadro que o servidor manda e diz para onde ir.
const teclas = { ArrowUp: "n", ArrowDown: "s", ArrowLeft: "o", ArrowRight: "l" };

export default function (el, props, island) {
  const estado = el.querySelector("[data-estado]");
  const canvas = el.querySelector("canvas");
  const g = canvas.getContext("2d");
  const nomes = new TextDecoder();
  const apertadas = new Set();
  let ws, espera = 500;

  const conectar = () => {
    // O endereço relativo com ws: é do navegador novo; assim vale em todos.
    ws = new WebSocket(new URL(props.endereco, location.href).href.replace(/^http/, "ws"));
    ws.binaryType = "arraybuffer";
    ws.onopen = () => { espera = 500; };
    ws.onmessage = ({ data }) => desenhar(new DataView(data));
    ws.onclose = ({ code }) => {
      if (island.signal.aborted) return;
      if (code === 1008) { estado.textContent = "Sua sessão terminou: entre de novo."; return; }
      estado.textContent = "Reconectando…";
      // Com sorteio, para que um deploy não traga todo mundo de volta junto.
      setTimeout(conectar, espera * (0.5 + Math.random()));
      espera = Math.min(espera * 2, 10000);
    };
  };

  const desenhar = (v) => {
    let i = 5;
    const quantos = v.getUint8(4);
    g.clearRect(0, 0, canvas.width, canvas.height);
    for (let n = 0; n < quantos; n++) {
      const t = v.getUint8(i++);
      const nome = nomes.decode(new Uint8Array(v.buffer, i, t));
      i += t;
      const x = v.getUint16(i, true) / props.lado * canvas.width;
      const y = v.getUint16(i + 2, true) / props.lado * canvas.height;
      i += 4;
      g.beginPath();
      g.arc(x, y, 6, 0, 2 * Math.PI);
      g.fill();
      g.fillText(nome, x + 9, y + 4);
    }
    const frase = `${quantos} na arena`;
    if (estado.textContent !== frase) estado.textContent = frase;
    el.dataset.passo = v.getUint32(0, true);
  };

  canvas.addEventListener("keydown", (e) => { if (teclas[e.key]) { apertadas.add(teclas[e.key]); e.preventDefault(); } });
  canvas.addEventListener("keyup", (e) => apertadas.delete(teclas[e.key]));
  canvas.addEventListener("blur", () => apertadas.clear());
  const mandar = setInterval(() => {
    if (ws.readyState === WebSocket.OPEN) apertadas.forEach((d) => ws.send(new TextEncoder().encode(d)));
  }, 1000 / 30);
  island.signal.addEventListener("abort", () => { clearInterval(mandar); ws.close(); });
  conectar();
}
