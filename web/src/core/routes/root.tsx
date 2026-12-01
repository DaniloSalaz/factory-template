import { createRootRouteWithContext, Outlet } from "@tanstack/react-router";
import type { CoreContext } from "@/core/bootstrap";
import { Toaster } from "@/core/ui/sonner";

// The only <Toaster />: an app cannot edit the root, so it shows toasts with sonner's
// `toast()` and never mounts its own (two Toasters show every toast twice).
export const Route = createRootRouteWithContext<CoreContext>()({
  component: () => (
    <>
      <Outlet />
      <Toaster />
    </>
  ),
});
