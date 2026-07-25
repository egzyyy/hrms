import { createContext, useContext, useState, type ReactNode } from "react";
import { api, type Session } from "@/lib/api";
import { DEMO_ACCOUNTS } from "@/lib/seed";
import type { Role } from "@/lib/types";

interface AuthValue {
  session: Session | null;
  login(email: string): Promise<void>;
  logout(): void;
  setRole(role: Role): Promise<void>;
}

const AuthContext = createContext<AuthValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(null);
  const login = async (email: string) => { setSession(await api.auth.login(email)); };
  const logout = () => setSession(null);
  const setRole = async (role: Role) => {
    const acct = DEMO_ACCOUNTS.find((a) => a.role === role);
    if (acct) setSession(await api.auth.login(acct.email));
  };
  return <AuthContext.Provider value={{ session, login, logout, setRole }}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}
