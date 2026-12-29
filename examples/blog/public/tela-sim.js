// Worker da tela cheia: cada passo é uma chamada ao WebAssembly.
onmessage = async ({ data: endereco }) => {
  try {
    const { instance } = await WebAssembly.instantiateStreaming(fetch(endereco));
    let x = 0;
    const passo = () => {
      x = instance.exports.passo(x, 4);
      postMessage({ x, isolada: crossOriginIsolated });
    };
    passo();
    setInterval(passo, 1000 / 30);
  } catch (e) {
    postMessage({ erro: String(e) });
  }
};
