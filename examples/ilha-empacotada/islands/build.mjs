// Empacota cada src/*.ts num módulo. A trilha diz em TRILHA_OUT onde gravar.
import { context } from "esbuild";

const ctx = await context({
  entryPoints: ["src/cena.ts"],
  outdir: process.env.TRILHA_OUT,
  bundle: true,
  format: "esm",
  splitting: true, // um import() vira um pedaço à parte
  minify: true,
  target: "es2022",
  legalComments: "eof",
  logLevel: "info",
});
if (process.argv.includes("--watch")) {
  await ctx.watch();
} else {
  await ctx.rebuild();
  await ctx.dispose();
}
