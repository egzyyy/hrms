import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, it, expect } from "vitest";
import { MemoryRouter } from "react-router-dom";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { AuthProvider } from "@/lib/auth/AuthContext";
import { AppRoutes } from "./router";

function renderApp() {
  const qc = new QueryClient();
  return render(
    <QueryClientProvider client={qc}>
      <AuthProvider>
        <MemoryRouter initialEntries={["/login"]}><AppRoutes /></MemoryRouter>
      </AuthProvider>
    </QueryClientProvider>,
  );
}

describe("login flow", () => {
  it("logs in as admin and lands on the dashboard shell", async () => {
    renderApp();
    await userEvent.type(screen.getByLabelText(/email/i), "admin@hrms.demo");
    await userEvent.type(screen.getByLabelText(/password/i), "demo");
    await userEvent.click(screen.getByRole("button", { name: /sign in/i }));
    await waitFor(() => expect(screen.getByRole("heading", { name: /dashboard/i })).toBeInTheDocument());
  });
});
