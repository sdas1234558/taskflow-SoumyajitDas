import { createContext, useContext, useMemo, useState } from "react";

type User = {
  id: string;
  name: string;
  email: string;
};

type AuthState = {
  token: string;
  user: User;
};

type AuthContextValue = {
  token: string | null;
  user: User | null;
  isAuthenticated: boolean;
  login: (state: AuthState) => void;
  logout: () => void;
};

const storageKey = "taskflow_auth";

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

function readStoredAuth(): AuthState | null {
  const raw = localStorage.getItem(storageKey);
  if (!raw) {
    return null;
  }

  try {
    const parsed = JSON.parse(raw) as AuthState;
    if (!parsed.token || !parsed.user) {
      return null;
    }

    return parsed;
  } catch {
    return null;
  }
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [state, setState] = useState<AuthState | null>(() => readStoredAuth());

  const value = useMemo<AuthContextValue>(() => {
    return {
      token: state?.token ?? null,
      user: state?.user ?? null,
      isAuthenticated: Boolean(state?.token),
      login: (next) => {
        setState(next);
        localStorage.setItem(storageKey, JSON.stringify(next));
      },
      logout: () => {
        setState(null);
        localStorage.removeItem(storageKey);
      }
    };
  }, [state]);

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within AuthProvider");
  }

  return context;
}

export type { User, AuthState };
