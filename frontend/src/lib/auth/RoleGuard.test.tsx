import { describe, it, expect } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Routes, Route } from "react-router-dom";
import { AuthProvider, useAuth } from "./AuthContext";
import { RoleGuard } from "./RoleGuard";
import { useEffect } from "react";

function LoginAs({ role }: { role: "admin" | "manager" | "employee" }) {
  const { setRole } = useAuth();
  useEffect(() => { void setRole(role); }, [role, setRole]);
  return null;
}

describe("RoleGuard", () => {
  it("blocks a role that is not allowed", async () => {
    render(
      <AuthProvider>
        <MemoryRouter initialEntries={["/admin-only"]}>
          <LoginAs role="employee" />
          <Routes>
            <Route path="/admin-only" element={<RoleGuard allow={["admin"]}><div>SECRET</div></RoleGuard>} />
            <Route path="/dashboard" element={<div>DASH</div>} />
          </Routes>
        </MemoryRouter>
      </AuthProvider>,
    );
    await waitFor(() => expect(screen.getByText("DASH")).toBeInTheDocument());
    expect(screen.queryByText("SECRET")).not.toBeInTheDocument();
  });
});
