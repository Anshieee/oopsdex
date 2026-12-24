// The files that somebody chose, in the form that Go asks for. Go decides which ones it
// reads. Nothing here sends anything.
//
// A project is a tree. A folder is { list }, and a file is { size, bytes }. Both list and
// bytes are functions, so nothing is read before Go needs it.

const failed = () => Promise.reject(new Error("can't be read"));

// blob is null for a file that the browser couldn't open.
const file = (blob) => (blob ? { size: blob.size, bytes: async () => new Uint8Array(await blob.arrayBuffer()) } : { size: 0, bytes: failed });

// folder keeps its list, because Go asks for it several times.
function folder(list) {
  let known;
  return { list: () => (known ??= list()) };
}

// fromPaths makes a tree from names like "src/app.js". What they lead to is already a file
// of a tree.
export function fromPaths(files) {
  const top = new Map();
  for (const [path, node] of files) {
    const parts = path.split(/[/\\]/).filter((part) => part && part !== ".");
    if (!parts.length || parts.includes("..")) continue;
    let here = top;
    for (const part of parts.slice(0, -1)) {
      if (!(here.get(part) instanceof Map)) here.set(part, new Map());
      here = here.get(part);
    }
    if (!(here.get(parts.at(-1)) instanceof Map)) here.set(parts.at(-1), node);
  }
  const finish = (map) => folder(async () => new Map([...map].map(([name, node]) => [name, node instanceof Map ? finish(node) : node])));
  return finish(top);
}

// fromFiles is for a list of paths with their files.
export const fromFiles = (files) => fromPaths(files.map(([path, blob]) => [path, file(blob)]));

// Go leaves these folders out. For browsers that list all files first, we do it earlier.
export const HEAVY = /(^|\/)(node_modules|vendor|\.git\/(objects|logs))\//;

// withPaths gives each chosen file its path. folder is the name of the folder that they are
// in, or empty for files that somebody chose one by one.
export function withPaths(list) {
  const files = [...list];
  const folder = files[0]?.webkitRelativePath?.split("/")[0] ?? "";
  if (folder) {
    return { folder, files: files.map((f) => [f.webkitRelativePath.slice(folder.length + 1), f]).filter(([path]) => !HEAVY.test(path)) };
  }
  const taken = new Set();
  return { folder, files: files.map((f) => {
    let name = f.name.replace(/( ?\(\d+\)| \d)(?=\.(lock|json|yaml|txt|mod)$)/, ""); // "composer (1).lock" is a second download
    while (taken.has(name)) name = `other/${name}`;
    taken.add(name);
    return [name, f];
  }) };
}

// fromFolder is for a folder that the browser lets us look into. It isn't listed before Go
// asks, so a large node_modules costs nothing.
export const fromFolder = (handle) => folder(async () => {
  const out = new Map();
  const waiting = [];
  for await (const child of handle.values()) {
    if (child.kind === "directory") out.set(child.name, fromFolder(child));
    else waiting.push(child.getFile().then(file, () => file(null)).then((node) => out.set(child.name, node)));
  }
  await Promise.all(waiting);
  return out;
});

export async function isZip(blob) {
  const [a, b, c, d] = new Uint8Array(await blob.slice(0, 4).arrayBuffer());
  return a === 0x50 && b === 0x4b && c === 3 && d === 4;
}

// Older programs don't write names in UTF-8. Then a name looks strange, but no two are the same.
function readName(bytes) {
  try {
    return new TextDecoder("utf-8", { fatal: true }).decode(bytes);
  } catch {
    return new TextDecoder("latin1").decode(bytes);
  }
}

// fromZip reads the list at the end of a ZIP file. It unpacks a file when Go asks for it.
// It returns the tree and the name of the project.
export async function fromZip(blob) {
  const bad = () => new Error("This ZIP file is damaged or incomplete. Download it again.");
  // The end has a comment of up to 65,535 bytes.
  const tailStart = Math.max(0, blob.size - 65557);
  const tail = new DataView(await blob.slice(tailStart).arrayBuffer());
  let end = tail.byteLength - 22;
  while (end >= 0 && tail.getUint32(end, true) !== 0x06054b50) end--;
  if (end < 0) throw bad();
  const size = tail.getUint32(end + 12, true);
  const start = tail.getUint32(end + 16, true);
  if (start === 0xffffffff) throw new Error("This ZIP file is too large for the browser. Unpack it, and open the folder.");
  if (start + size > blob.size) throw bad();

  const data = new Uint8Array(await blob.slice(start, start + size).arrayBuffer());
  const view = new DataView(data.buffer);
  const files = [];
  for (let at = 0; at < size;) { // a ZIP also has their number, but it is wrong for more than 65,535
    if (at + 46 > size || view.getUint32(at, true) !== 0x02014b50) throw bad();
    const [flags, method] = [view.getUint16(at + 8, true), view.getUint16(at + 10, true)];
    const [packed, full] = [view.getUint32(at + 20, true), view.getUint32(at + 24, true)];
    const nameEnd = at + 46 + view.getUint16(at + 28, true);
    const unix = view.getUint8(at + 5) === 3 ? view.getUint16(at + 40, true) & 0xf000 : 0;
    const place = view.getUint32(at + 42, true);
    const name = readName(data.subarray(at + 46, nameEnd));
    at = nameEnd + view.getUint16(at + 30, true) + view.getUint16(at + 32, true);
    if (at > size) throw bad();
    if (/[/\\]$/.test(name) || unix === 0xa000 || name.startsWith("__MACOSX/")) continue; // a folder, a link, or notes of a Mac
    const readable = !(flags & 1) && (method === 0 || method === 8); // not with a password
    files.push([name, { size: full, bytes: readable ? () => unpack(blob, place, packed, full, method) : failed }]);
  }

  // Most ZIP files have one folder with everything in it.
  const top = files[0]?.[0].split("/")[0] + "/";
  const inside = files.length > 0 && files.every(([name]) => name.startsWith(top));
  if (inside) for (const entry of files) entry[0] = entry[0].slice(top.length);
  // GitHub writes the commit into the comment. Then everything in the file is in Git, also
  // a .env file, and Go looks for this folder to know that.
  if (/^[0-9a-f]{40}$/.test(readName(new Uint8Array(tail.buffer, end + 22)))) files.push([".git/HEAD", { size: 0, bytes: failed }]);
  return { tree: fromPaths(files), name: inside ? top.slice(0, -1).replace(/-[0-9a-f]{40}$/, "") : "" };
}

async function unpack(blob, place, packed, full, method) {
  const head = new DataView(await blob.slice(place, place + 30).arrayBuffer());
  const start = place + 30 + head.getUint16(26, true) + head.getUint16(28, true);
  const part = blob.slice(start, start + packed);
  if (method === 0) return new Uint8Array(await part.arrayBuffer());
  if (full > 100 << 20) throw new Error("too large");
  // The size is known, so a small file can't become a huge one.
  const out = new Uint8Array(full);
  let at = 0;
  for await (const piece of read(part.stream().pipeThrough(new DecompressionStream("deflate-raw")))) {
    if (at + piece.length > full) throw new Error("larger than it says");
    out.set(piece, at);
    at += piece.length;
  }
  if (at !== full) throw new Error("smaller than it says");
  return out;
}

// read is for browsers that can't loop over a stream yet.
async function* read(stream) {
  const reader = stream.getReader();
  try {
    for (let next = await reader.read(); !next.done; next = await reader.read()) yield next.value;
  } finally {
    reader.cancel().catch(() => {});
  }
}

// fileSystem answers Go's questions about files, like Node.js does it. It can only read.
// opened is called for every file of the project, and print gets what the program prints.
export function fileSystem(tree, { opened = () => {}, print }) {
  const error = (code) => Object.assign(new Error(code), { code });
  const known = new Map([["/", tree]]);
  const find = async (path) => {
    if (known.has(path)) return known.get(path);
    const slash = path.lastIndexOf("/");
    const parent = await find(path.slice(0, slash) || "/");
    const node = parent?.list && (await parent.list()).get(path.slice(slash + 1));
    known.set(path, node);
    return node;
  };
  const about = (node) => ({
    dev: 1, ino: 1, mode: node.list ? 0o40755 : 0o100644, nlink: 1, uid: 0, gid: 0, rdev: 0,
    size: node.size ?? 0, blksize: 4096, blocks: 1, atimeMs: 0, mtimeMs: 0, ctimeMs: 0,
    isDirectory: () => Boolean(node.list),
  });
  // answer runs one of the functions below, and gives its result to Go. A file that the
  // browser can't read is an error for Go too, which then goes on with the next one. Errors of
  // the browser have numbers as code, and Go only knows texts.
  const answer = (run) => (...args) => {
    const done = args.pop();
    run(...args).then((result) => [null, result], (e) => [typeof e.code === "string" ? e : error("EIO")]).then((result) => done(...result));
  };
  const get = async (path) => (await find(path)) ?? Promise.reject(error("ENOENT"));
  const stat = answer(async (path) => about(await get(path)));
  const open = new Map();
  let next = 3; // 0 to 2 are what the program reads and prints

  const fs = {
    constants: { O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_TRUNC: 512, O_APPEND: 1024, O_EXCL: 128, O_DIRECTORY: 65536 },
    writeSync(fd, data) {
      print(fd, data.slice());
      return data.length;
    },
    write: answer(async (fd, data, from, length) => fs.writeSync(fd, data.subarray(from, from + length))),
    open: answer(async (path) => {
      const node = await get(path);
      const data = node.list ? null : await node.bytes();
      if (data && path.startsWith("/project/")) opened();
      open.set(next, { node, data, at: 0 });
      return next++;
    }),
    close: answer(async (fd) => void open.delete(fd)),
    fstat: answer(async (fd) => about(open.get(fd).node)),
    stat,
    lstat: stat,
    readdir: answer(async (path) => [...(await (await get(path)).list()).keys()]),
    read: answer(async (fd, into, from, length, position) => {
      const file = open.get(fd);
      if (!file.data) throw error("EISDIR");
      const at = position ?? file.at;
      const part = file.data.subarray(at, at + length);
      into.set(part, from);
      if (position === null) file.at += part.length;
      return part.length;
    }),
  };
  for (const name of ["chmod", "chown", "fchmod", "fchown", "fsync", "ftruncate", "lchown", "link", "mkdir", "readlink",
    "rename", "rmdir", "symlink", "truncate", "unlink", "utimes"]) {
    fs[name] = (...args) => args.pop()(error("ENOSYS"));
  }
  return fs;
}
