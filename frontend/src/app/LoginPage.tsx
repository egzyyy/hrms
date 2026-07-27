import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "@/lib/auth/AuthContext";

export function LoginPage() {
  const { login } = useAuth();
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    try { await login(email, password); navigate("/dashboard"); }
    catch { setError("Invalid credentials"); }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-background">
      <form onSubmit={onSubmit} className="w-[400px] bg-surface border border-border rounded-card p-8 shadow-sm space-y-4">
        <h1 className="text-xl font-semibold text-center">Sign in to HRMS</h1>
        {error && <p className="text-sm text-danger">{error}</p>}
        <div>
          <label htmlFor="email" className="text-sm font-medium">Email</label>
          <input id="email" value={email} onChange={(e) => setEmail(e.target.value)}
            className="w-full h-10 border border-border rounded-control px-3 mt-1" />
        </div>
        <div>
          <label htmlFor="password" className="text-sm font-medium">Password</label>
          <input id="password" type="password" value={password} onChange={(e) => setPassword(e.target.value)}
            className="w-full h-10 border border-border rounded-control px-3 mt-1" />
        </div>
        <button type="submit" className="w-full h-10 bg-primary text-white rounded-control font-medium">Sign in</button>
        <p className="text-xs text-text-secondary text-center">Demo: admin@hrms.demo / manager@hrms.demo / employee@hrms.demo</p>
      </form>
    </div>
  );
}
