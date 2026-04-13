const baseUrl = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

type ApiError = {
  error: string;
  fields?: Record<string, string>;
};

async function request<T>(path: string, init: RequestInit = {}, token?: string): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`${baseUrl}${path}`, {
      ...init,
      headers: {
        "Content-Type": "application/json",
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(init.headers ?? {})
      }
    });
  } catch {
    throw { error: "Unable to reach API server. Check backend and CORS settings." } as ApiError;
  }

  if (!response.ok) {
    let parsedError: ApiError = { error: "request failed" };
    try {
      parsedError = (await response.json()) as ApiError;
    } catch {
      parsedError = { error: response.statusText || "request failed" };
    }

    throw parsedError;
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return (await response.json()) as T;
}

export type AuthResponse = {
  token: string;
  user: {
    id: string;
    name: string;
    email: string;
  };
};

export type Project = {
  id: string;
  name: string;
  description?: string;
  owner_id: string;
  created_at: string;
};

export type Task = {
  id: string;
  title: string;
  description?: string;
  status: "todo" | "in_progress" | "done";
  priority: "low" | "medium" | "high";
  project_id: string;
  assignee_id?: string;
  creator_id: string;
  due_date?: string;
  created_at: string;
  updated_at: string;
};

export async function register(payload: { name: string; email: string; password: string }) {
  return request<AuthResponse>("/auth/register", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export async function login(payload: { email: string; password: string }) {
  return request<AuthResponse>("/auth/login", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export async function getProjects(token: string) {
  return request<{ projects: Project[] }>("/projects", {}, token);
}

export async function createProject(token: string, payload: { name: string; description?: string }) {
  return request<Project>("/projects", {
    method: "POST",
    body: JSON.stringify(payload)
  }, token);
}

export async function getProjectById(token: string, id: string) {
  return request<Project & { tasks: Task[] }>(`/projects/${id}`, {}, token);
}

export async function getProjectTasks(token: string, id: string, filters: { status?: string; assignee?: string }) {
  const query = new URLSearchParams();
  if (filters.status) {
    query.set("status", filters.status);
  }
  if (filters.assignee) {
    query.set("assignee", filters.assignee);
  }

  const suffix = query.toString() ? `?${query.toString()}` : "";
  return request<{ tasks: Task[] }>(`/projects/${id}/tasks${suffix}`, {}, token);
}

export async function createTask(token: string, projectId: string, payload: Partial<Task> & { title: string }) {
  return request<Task>(`/projects/${projectId}/tasks`, {
    method: "POST",
    body: JSON.stringify(payload)
  }, token);
}

export async function updateTask(token: string, taskId: string, payload: Partial<Task>) {
  return request<Task>(`/tasks/${taskId}`, {
    method: "PATCH",
    body: JSON.stringify(payload)
  }, token);
}

export async function deleteTask(token: string, taskId: string) {
  return request<void>(`/tasks/${taskId}`, {
    method: "DELETE"
  }, token);
}

export type { ApiError };
