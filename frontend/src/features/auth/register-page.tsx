import { FormEvent, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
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
      <Card className="w-full max-w-[460px] border-border/80 shadow-xl">
        <CardHeader>
          <CardTitle>Create account</CardTitle>
          <CardDescription>Set up your TaskFlow workspace.</CardDescription>
        </CardHeader>

        <CardContent className="space-y-4">
          <form onSubmit={onSubmit} className="form-grid">
            <div className="space-y-2">
              <Label htmlFor="name">Name</Label>
              <Input id="name" type="text" value={name} onChange={(e) => setName(e.target.value)} required />
            </div>

            <div className="space-y-2">
              <Label htmlFor="email">Email</Label>
              <Input id="email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
            </div>

            <div className="space-y-2">
              <Label htmlFor="password">Password</Label>
              <Input
                id="password"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                minLength={8}
              />
            </div>

            {error ? (
              <Alert variant="destructive">
                <AlertTitle>Registration failed</AlertTitle>
                <AlertDescription>{error}</AlertDescription>
              </Alert>
            ) : null}

            <Button type="submit" disabled={isLoading}>
              {isLoading ? "Creating..." : "Create account"}
            </Button>
          </form>

          <p>
            Already registered? <Link to="/login">Sign in</Link>
          </p>
        </CardContent>
      </Card>
    </main>
  );
}
