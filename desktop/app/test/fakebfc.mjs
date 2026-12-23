// The fake bfc of the tests: it answers from files in the directory it runs
// in, never from a plans ref. It is desktop/internal/bfccli/testdata/fakebfc
// in JavaScript:
//
//   - "version --json" prints {"version": "<FAKEBFC_VERSION or v9.9.9>"}.
//   - any other command prints the file named by its arguments joined with "_"
//     plus ".json" (such as list_--json.json) to stdout; a file <name>.err is
//     printed to stderr with exit code 1 instead; without either it fails like
//     bfc with an unknown command.
//   - "args" prints its working directory and arguments, one per line.
//   - "sleep" waits 10 seconds.
//
// "answer" first streams answer.stream to stderr and hangs while answer.hang
// exists. "firstmate …" appends "start|<arguments>" and "end|<arguments>" to
// firstmate.trace, sleeps 150 ms while firstmate.delay exists, and hangs while
// firstmate.hang exists: on an interrupt it writes firstmate.interrupted and
// fails, as bfc firstmate does. With firstmate.echo, "firstmate -m <text>"
// prints a reply event whose text is "echo: <text>".
//
// A file <command>.json (the first argument only) is the fallback for any
// arguments of that command. Every call is appended to calls.log, one line of
// arguments separated by "|".
import { appendFileSync, existsSync, readFileSync, writeFileSync } from "node:fs";
import { setTimeout as sleep } from "node:timers/promises";

const args = process.argv.slice(2);
const [command] = args;

function read(name) {
  try {
    return readFileSync(name);
  } catch {
    return null;
  }
}

/** end ends the process after what was written is out. */
function end(code, stream, data = "") {
  stream.write(data, () => process.exit(code));
  return new Promise(() => {});
}

if (command === "version") await end(0, process.stdout, JSON.stringify({ version: process.env.FAKEBFC_VERSION || "v9.9.9" }) + "\n");
if (command === "args") await end(0, process.stdout, [process.cwd(), ...args.slice(1)].join("\n") + "\n");
if (command === "sleep") {
  await sleep(10_000);
  process.exit(0);
}
appendFileSync("calls.log", args.join("|") + "\n");

if (command === "answer") {
  const stream = read("answer.stream");
  if (stream) {
    for (const line of stream.toString().replace(/\n+$/, "").split("\n")) {
      process.stderr.write(line + "\n");
      await sleep(10);
    }
  }
  while (existsSync("answer.hang")) await sleep(20);
}

if (command === "firstmate") {
  const trace = (what) => appendFileSync("firstmate.trace", `${what}|${args.join("|")}\n`);
  let interrupted = false;
  process.on("SIGINT", () => (interrupted = true));
  trace("start");
  if (existsSync("firstmate.delay")) await sleep(150);
  while (existsSync("firstmate.hang")) {
    if (interrupted) {
      writeFileSync("firstmate.interrupted", "");
      trace("end");
      await end(1, process.stderr, "Error: context canceled\n");
    }
    await sleep(20);
  }
  trace("end");
  if (existsSync("firstmate.echo") && args.length === 4 && args[1] === "-m") {
    await end(0, process.stdout, '{"kind":"text","text":"working"}\n' + JSON.stringify({ kind: "reply", text: `echo: ${args[2]}` }) + "\n");
  }
}

for (const name of [args.join("_"), command]) {
  const failure = read(`${name}.err`);
  if (failure) await end(1, process.stderr, failure);
  const answer = read(`${name}.json`);
  if (answer) await end(0, process.stdout, answer);
}
await end(1, process.stderr, `Error: unknown command "${args.join(" ")}" for "bfc"\n`);
