// `mise run ui:add <component>…`: adds shadcn components to src/app/ui ([A]) without
// touching src/core. The CLI only reads ./components.json (core's, [P]) and has no flag or
// variable for another one; `--cwd src/app` needs a package.json there and starts `init`.
// So this runs `shadcn add --path src/app/ui`, which writes the item *and its registry
// dependencies* there with imports from core's aliases (`@/core/ui/<x>`), and then:
//   - deletes the copies of dependencies that core already has (core/ui/<x>.tsx exists), so
//     there is one Button, the one that comes with template:sync;
//   - points `@/core/ui/<x>` to `@/app/ui/<x>` when <x> exists only in the app.
// Files that were already in src/app/ui are never overwritten (the CLI is told "no").
import { spawnSync } from "node:child_process";
import { existsSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";

// Keep in step with the version in web/README.md.
const shadcn = "shadcn@4.23.0";
const appDir = "src/app/ui";
const coreDir = "src/core/ui";

const componentName = (file: string) => file.replace(/\.tsx?$/, "");

function listComponents(dir: string): Set<string> {
  if (!existsSync(dir)) {
    return new Set();
  }
  return new Set(
    readdirSync(dir)
      .filter((f) => /\.tsx?$/.test(f))
      .map(componentName),
  );
}

// Which of the files the CLI just created are copies of core components (to delete) and
// which stay in the app.
export function planCleanup(
  created: readonly string[],
  core: ReadonlySet<string>,
): { remove: string[]; keep: string[] } {
  const remove: string[] = [];
  const keep: string[] = [];
  for (const name of created) {
    (core.has(name) ? remove : keep).push(name);
  }
  return { remove, keep };
}

// Rewrites `@/core/ui/<x>` to `@/app/ui/<x>` for every <x> that core does not have.
export function rewriteImports(source: string, core: ReadonlySet<string>): string {
  return source.replace(/(["'])@\/core\/ui\/([\w-]+)\1/g, (match, quote: string, name: string) =>
    core.has(name) ? match : `${quote}@/app/ui/${name}${quote}`,
  );
}

function run(cmd: string, args: string[], input?: string): void {
  const res = spawnSync(cmd, args, {
    stdio: [input === undefined ? "inherit" : "pipe", "inherit", "inherit"],
    ...(input === undefined ? {} : { input }),
  });
  if (res.status !== 0) {
    throw new Error(`${cmd} ${args.join(" ")} failed with status ${String(res.status)}`);
  }
}

function coreStatus(): string {
  const res = spawnSync("git", ["status", "--porcelain", "--", "src/core"], { encoding: "utf8" });
  if (res.status !== 0) {
    throw new Error(`git status failed: ${res.stderr}`);
  }
  return res.stdout;
}

function main(items: string[]): void {
  if (items.length === 0 || items.some((i) => i.startsWith("-"))) {
    throw new Error("usage: mise run ui:add <component>… (no CLI flags)");
  }
  const core = listComponents(coreDir);
  const before = listComponents(appDir);
  const coreBefore = coreStatus();

  // "n" to every overwrite prompt: an existing file in src/app/ui is the app's to change.
  run("npx", [shadcn, "add", "--yes", "--path", appDir, ...items], "n\n".repeat(100));

  // Some registry items also write CSS variables to the configured stylesheet
  // (src/core/styles.css). That is core: the app puts them in src/app/theme.css.
  if (coreStatus() !== coreBefore) {
    throw new Error(
      "shadcn changed src/core (see `git status src/core`): revert it with `git checkout -- src/core` " +
        "and move what it added (CSS variables) to src/app/theme.css",
    );
  }

  const created = [...listComponents(appDir)].filter((n) => !before.has(n));
  const { remove, keep } = planCleanup(created, core);
  for (const name of remove) {
    rmSync(`${appDir}/${name}.tsx`, { force: true });
  }
  const files = keep.map((name) => `${appDir}/${name}.tsx`).filter((f) => existsSync(f));
  for (const file of files) {
    writeFileSync(file, rewriteImports(readFileSync(file, "utf8"), core));
  }
  // Registry code does not always pass our Biome rules (a11y): the files stay, and what
  // Biome still reports is fixed in the code before committing, not by relaxing a rule.
  const lint =
    files.length > 0
      ? spawnSync("npx", ["biome", "check", "--write", ...files], { stdio: "inherit" }).status
      : 0;
  console.log(
    `src/app/ui: ${keep.length > 0 ? keep.join(", ") : "nothing new"}` +
      (remove.length > 0 ? ` (from core, not copied: ${remove.join(", ")})` : ""),
  );
  if (lint !== 0) {
    console.error("Biome reports problems in the files above: fix them before committing.");
    process.exitCode = 1;
  }
}

if (import.meta.main) {
  main(process.argv.slice(2));
}
