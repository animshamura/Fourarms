import { createContext, useContext, useState, type ReactNode } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { api, tokenStore } from "./api";

interface AuthState {
  authed: boolean;
  login: (org: string, email: string, password: string) => Promise<void>;
  register: (v: { organization_name: string; organization_slug: string; full_name: string; email: string; password: string }) => Promise<void>;
  logout: () => void;
}

const Ctx = createContext<AuthState | null>(null);
interface Token { access_token: string }

export function AuthProvider({ children }: { children: ReactNode }) {
  const [authed, setAuthed] = useState(() => tokenStore.get() !== null);
  const qc = useQueryClient();
  const finish = (t: Token) => { qc.clear(); tokenStore.set(t.access_token); setAuthed(true); };
  const value: AuthState = {
    authed,
    login: async (organization_slug, email, password) =>
      finish(await api<Token>("/api/v1/auth/login", { body: { organization_slug, email, password } })),
    register: async (v) => finish(await api<Token>("/api/v1/auth/register", { body: v })),
    logout: () => { tokenStore.clear(); qc.clear(); setAuthed(false); },
  };
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

export function useAuth(): AuthState {
  const v = useContext(Ctx);
  if (!v) throw new Error("useAuth outside AuthProvider");
  return v;
}
