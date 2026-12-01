import { describe, expect, it } from "vitest";
import { planCleanup, rewriteImports } from "../shadcn-app.ts";

const core = new Set(["button", "popover", "input"]);

describe("planCleanup", () => {
  it("borra las copias de lo que ya está en core y deja lo propio de la app", () => {
    expect(planCleanup(["pagination", "button", "input-group"], core)).toEqual({
      remove: ["button"],
      keep: ["pagination", "input-group"],
    });
  });
});

describe("rewriteImports", () => {
  it("deja en core lo que core tiene y apunta a app/ui lo que solo tiene la app", () => {
    const src = [
      'import { Button } from "@/core/ui/button";',
      "import { InputGroup } from '@/core/ui/input-group';",
      'import { cn } from "cn";',
    ].join("\n");
    expect(rewriteImports(src, core)).toBe(
      [
        'import { Button } from "@/core/ui/button";',
        "import { InputGroup } from '@/app/ui/input-group';",
        'import { cn } from "cn";',
      ].join("\n"),
    );
  });
});
