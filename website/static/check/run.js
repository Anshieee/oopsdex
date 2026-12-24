// Runs the Go program in website/browser/ on a tree of files.
import "./wasm_exec.js"; // comes with Go, and adds Go to the page
import { fileSystem, fromFiles } from "./files.js";

// load gets the program and the handbook. Both functions return the bytes of a file.
export async function load(getProgram, getData) {
  const [packed, data] = await Promise.all([getProgram(), getData()]);
  const { handbook, example } = JSON.parse(new TextDecoder().decode(data));
  return { program: await WebAssembly.compile(await unpack(packed)), handbook: fromTexts(handbook), example: fromTexts(example) };
}

// Some web servers unpack a .gz file by themselves.
async function unpack(bytes) {
  const [first, second] = new Uint8Array(bytes, 0, 2);
  if (first !== 0x1f || second !== 0x8b) return bytes;
  return new Response(new Blob([bytes]).stream().pipeThrough(new DecompressionStream("gzip"))).arrayBuffer();
}

const fromTexts = (texts) => fromFiles(Object.entries(texts).map(([name, text]) => [name, new Blob([text])]));

// run starts the program with "check" or "ask", and returns its answer.
export async function run(command, { program, handbook }, project, opened) {
  const printed = ["", ""];
  const decoders = [new TextDecoder(), new TextDecoder()];
  const all = { list: async () => new Map([["handbook-files", handbook], ["project", project]]) };
  const print = (fd, data) => { printed[fd - 1] += decoders[fd - 1].decode(data, { stream: true }); };
  const go = new globalThis.Go();
  go.argv = ["browser", command, "/handbook-files", "/project"];
  const instance = await WebAssembly.instantiate(program, go.importObject);
  globalThis.fs = fileSystem(all, { opened, print }); // the program takes it when it starts
  await go.run(instance);
  // Go forgets its own timers when it ends, and they would then throw an error.
  for (const timer of go._scheduledTimeouts.values()) clearTimeout(timer);
  let answer;
  try {
    answer = JSON.parse(printed[0]);
  } catch {
    throw new Error(printed[1].split("\n")[0] || "The check stopped.");
  }
  if (answer.error) throw new Error(answer.error);
  return answer;
}
