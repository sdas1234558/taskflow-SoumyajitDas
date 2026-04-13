import { FormEvent, useEffect, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Navbar } from "../../components/navbar";
import { createProject, getProjects, type ApiError, type Project } from "../../lib/api/client";
import { useAuth } from "../auth/auth-context";

export function ProjectsPage() {
  const navigate = useNavigate();
  const { token, logout } = useAuth();
  const [projects, setProjects] = useState<Project[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isCreating, setIsCreating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [name, setName] = useState("");
  const [description, setDescription] = useState("");

  useEffect(() => {
    async function loadProjects() {
      if (!token) {
        return;
      }

      setIsLoading(true);
      setError(null);
      try {
        const response = await getProjects(token);
        setProjects(response.projects);
      } catch (err) {
        const apiError = err as ApiError;
        if (apiError.error === "unauthorized") {
          logout();
          navigate("/login", { replace: true });
          return;
        }
        setError(apiError.error || "Failed to load projects");
      } finally {
        setIsLoading(false);
      }
    }

    void loadProjects();
  }, [token, logout, navigate]);

  async function onCreateProject(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!token || !name.trim()) {
      return;
    }

    setIsCreating(true);
    setError(null);

    try {
      const created = await createProject(token, {
        name: name.trim(),
        description: description.trim() || undefined
      });
      setProjects((current) => [created, ...current]);
      setName("");
      setDescription("");
    } catch (err) {
      const apiError = err as ApiError;
      setError(apiError.error || "Failed to create project");
    } finally {
      setIsCreating(false);
    }
  }

  return (
    <div className="page-shell">
      <Navbar />

      <main className="content-grid">
        <section className="panel">
          <h2>Create project</h2>
          <form onSubmit={onCreateProject} className="form-grid">
            <label>
              Name
              <input value={name} onChange={(e) => setName(e.target.value)} required />
            </label>
            <label>
              Description
              <textarea value={description} onChange={(e) => setDescription(e.target.value)} rows={3} />
            </label>
            <button type="submit" disabled={isCreating}>
              {isCreating ? "Creating..." : "Create project"}
            </button>
          </form>
        </section>

        <section className="panel">
          <h2>Your projects</h2>
          {isLoading ? <p>Loading projects...</p> : null}
          {error ? <p className="error-text">{error}</p> : null}

          {!isLoading && !error && projects.length === 0 ? (
            <p>No projects yet. Create your first one.</p>
          ) : null}

          <ul className="project-list">
            {projects.map((project) => (
              <li key={project.id}>
                <Link to={`/projects/${project.id}`}>{project.name}</Link>
                <p>{project.description || "No description"}</p>
              </li>
            ))}
          </ul>
        </section>
      </main>
    </div>
  );
}
