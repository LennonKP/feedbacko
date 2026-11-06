import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { RouterProvider } from "@tanstack/react-router";
import { Toaster } from "@/components/ui/sonner";
import { router } from "./app/router";
import { SessionProvider } from "./features/auth/SessionProvider";
import "./globals.css";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <SessionProvider>
      <RouterProvider router={router} />
      <Toaster />
    </SessionProvider>
  </StrictMode>,
);
