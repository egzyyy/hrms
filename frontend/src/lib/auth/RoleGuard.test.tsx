import { describe, it, expect } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Routes, Route } from "react-router-dom";
import { useEffect } from "react";
import { AuthProvider, useAuth } from "./AuthContext";
import { RoleGuard } from "./RoleGuard";

// Mounts the guarded routes only once the employee session is established,
// so the guard's first evaluation sees a logged-in employee (not the
// logged-out state, which would redirect to /login and unmount).
function Harness() {
  const { session, setRole } = useAuth();
  useEffect(() => {
    void setRole("employee");
  }, [setRole]);
  if (!session) return <div>loading</div>;
  return (
    <MemoryRouter initialEntries={["/admin-only"]}>
      <Routes>
        <Route
          path="/admin-only"
          element={
            <RoleGuard allow={["admin"]}>
              <div>SECRET</div>
            </RoleGuard>
          }
        />
        <Route path="/dashboard" element={<div>DASH</div>} />
      </Routes>
    </MemoryRouter>
  );
}

// Mounts the guarded route only once the employee session is established,
// and the guard's `allow` list includes "employee", so the guard should
// render the children instead of redirecting.
function AllowHarness() {
  const { session, setRole } = useAuth();
  useEffect(() => {
    void setRole("employee");
  }, [setRole]);
  if (!session) return <div>loading</div>;
  return (
    <MemoryRouter initialEntries={["/employee-only"]}>
      <Routes>
        <Route
          path="/employee-only"
          element={
            <RoleGuard allow={["employee"]}>
              <div>SECRET</div>
            </RoleGuard>
          }
        />
        <Route path="/login" element={<div>LOGIN</div>} />
      </Routes>
    </MemoryRouter>
  );
}

// No session is ever established (setRole is never called), so the guard's
// first evaluation sees the logged-out state and should redirect to /login.
function LoggedOutHarness() {
  return (
    <MemoryRouter initialEntries={["/employee-only"]}>
      <Routes>
        <Route
          path="/employee-only"
          element={
            <RoleGuard allow={["employee"]}>
              <div>SECRET</div>
            </RoleGuard>
          }
        />
        <Route path="/login" element={<div>LOGIN</div>} />
      </Routes>
    </MemoryRouter>
  );
}

describe("RoleGuard", () => {
  it("redirects a logged-in employee away from an admin-only route", async () => {
    render(
      <AuthProvider>
        <Harness />
      </AuthProvider>,
    );
    await waitFor(() => expect(screen.getByText("DASH")).toBeInTheDocument());
    expect(screen.queryByText("SECRET")).not.toBeInTheDocument();
  });

  it("renders the children for a logged-in employee allowed by the route", async () => {
    render(
      <AuthProvider>
        <AllowHarness />
      </AuthProvider>,
    );
    await waitFor(() => expect(screen.getByText("SECRET")).toBeInTheDocument());
    expect(screen.queryByText("LOGIN")).not.toBeInTheDocument();
  });

  it("redirects to /login when there is no session", async () => {
    render(
      <AuthProvider>
        <LoggedOutHarness />
      </AuthProvider>,
    );
    await waitFor(() => expect(screen.getByText("LOGIN")).toBeInTheDocument());
    expect(screen.queryByText("SECRET")).not.toBeInTheDocument();
  });
});
