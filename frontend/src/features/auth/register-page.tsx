import { FormEvent, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { register, type ApiError } from "../../lib/api/client";
import { useAuth } from "./auth-context";

export function RegisterPage() {
  const navigate = useNavigate();
  const { login } = useAuth();

  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(false);

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setError(null);

    if (!name.trim() || !email.trim() || password.length < 8) {
      setError("Name, email and password (min 8 chars) are required.");
      return;
    }

    setIsLoading(true);
    try {
      const response = await register({ name: name.trim(), email: email.trim(), password });
      login(response);
      navigate("/projects", { replace: true });
    } catch (err) {
      const apiError = err as ApiError;
      setError(apiError.error || "Registration failed");
    } finally {
      setIsLoading(false);
    }
  }

  return (
    <main className="auth-layout">
      <section className="auth-card">
        <h1>Create account</h1>
        <p>Set up your TaskFlow workspace.</p>

        <form onSubmit={onSubmit} className="form-grid">
          <label>
            Name
            <input type="text" value={name} onChange={(e) => setName(e.target.value)} required />
          </label>
          <label>
            Email
            <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
          </label>
          <label>
            Password
            <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required minLength={8} />
          </label>

          {error ? <p className="error-text">{error}</p> : null}

          <button type="submit" disabled={isLoading}>
            {isLoading ? "Creating..." : "Create account"}
          </button>
        </form>

        <p>
          Already registered? <Link to="/login">Sign in</Link>
        </p>
      </section>
    </main>
  );
}
