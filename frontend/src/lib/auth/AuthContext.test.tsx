import { describe, it, expect } from "vitest";
import { renderHook, act, waitFor } from "@testing-library/react";
import { AuthProvider, useAuth } from "./AuthContext";

const wrapper = ({ children }: { children: React.ReactNode }) => <AuthProvider>{children}</AuthProvider>;

describe("useAuth", () => {
  it("starts logged out, logs in, then logs out", async () => {
    const { result } = renderHook(() => useAuth(), { wrapper });
    expect(result.current.session).toBeNull();
    await act(async () => { await result.current.login("employee@hrms.demo", "employee123"); });
    await waitFor(() => expect(result.current.session?.role).toBe("employee"));
    act(() => result.current.logout());
    expect(result.current.session).toBeNull();
  });
});
