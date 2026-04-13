import { FormEvent, useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { Navbar } from "../../components/navbar";
import {
  createTask,
  deleteTask,
  getProjectById,
  getProjectTasks,
  updateTask,
  type ApiError,
  type Task
} from "../../lib/api/client";
import { useAuth } from "../auth/auth-context";

type FilterState = {
  status: "" | "todo" | "in_progress" | "done";
  assignee: string;
};

type TaskFormState = {
  title: string;
  description: string;
  status: Task["status"];
  priority: Task["priority"];
  assigneeId: string;
  dueDate: string;
};

type DrawerState =
  | {
      mode: "create";
      taskId?: undefined;
    }
  | {
      mode: "edit";
      taskId: string;
    };

const defaultFormState: TaskFormState = {
  title: "",
  description: "",
  status: "todo",
  priority: "medium",
  assigneeId: "",
  dueDate: ""
};

function toDateInput(value?: string): string {
  if (!value) {
    return "";
  }

  return value.slice(0, 10);
}

export function ProjectDetailPage() {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const { token, logout } = useAuth();

  const [projectName, setProjectName] = useState("Project");
  const [tasks, setTasks] = useState<Task[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [filters, setFilters] = useState<FilterState>({ status: "", assignee: "" });
  const [drawerState, setDrawerState] = useState<DrawerState | null>(null);
  const [taskForm, setTaskForm] = useState<TaskFormState>(defaultFormState);
  const [isSaving, setIsSaving] = useState(false);

  useEffect(() => {
    async function loadProject() {
      if (!token) {
        return;
      }

      setIsLoading(true);
      setError(null);
      try {
        const response = await getProjectById(token, id);
        setProjectName(response.name);
        setTasks(response.tasks);
      } catch (err) {
        const apiError = err as ApiError;
        if (apiError.error === "unauthorized") {
          logout();
          navigate("/login", { replace: true });
          return;
        }
        setError(apiError.error || "Failed to load project");
      } finally {
        setIsLoading(false);
      }
    }

    void loadProject();
  }, [id, token, logout, navigate]);

  useEffect(() => {
    async function loadFilteredTasks() {
      if (!token) {
        return;
      }

      try {
        const response = await getProjectTasks(token, id, {
          status: filters.status || undefined,
          assignee: filters.assignee.trim() || undefined
        });
        setTasks(response.tasks);
      } catch (err) {
        const apiError = err as ApiError;
        setError(apiError.error || "Failed to filter tasks");
      }
    }

    if (!isLoading) {
      void loadFilteredTasks();
    }
  }, [filters, id, isLoading, token]);

  const groupedCounts = useMemo(() => {
    return tasks.reduce(
      (acc, task) => {
        acc[task.status] += 1;
        return acc;
      },
      { todo: 0, in_progress: 0, done: 0 }
    );
  }, [tasks]);

  function openCreateDrawer() {
    setTaskForm(defaultFormState);
    setDrawerState({ mode: "create" });
  }

  function openEditDrawer(task: Task) {
    setTaskForm({
      title: task.title,
      description: task.description ?? "",
      status: task.status,
      priority: task.priority,
      assigneeId: task.assignee_id ?? "",
      dueDate: toDateInput(task.due_date)
    });
    setDrawerState({ mode: "edit", taskId: task.id });
  }

  function closeDrawer() {
    if (isSaving) {
      return;
    }
    setDrawerState(null);
  }

  async function onSubmitTaskForm(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!token || !taskForm.title.trim() || !drawerState) {
      return;
    }

    setIsSaving(true);
    setError(null);

    const payload = {
      title: taskForm.title.trim(),
      description: taskForm.description.trim() || undefined,
      status: taskForm.status,
      priority: taskForm.priority,
      assignee_id: taskForm.assigneeId.trim() || undefined,
      due_date: taskForm.dueDate || undefined
    };

    try {
      if (drawerState.mode === "create") {
        const created = await createTask(token, id, payload);
        setTasks((current) => [created, ...current]);
      } else {
        const updated = await updateTask(token, drawerState.taskId, payload);
        setTasks((current) => current.map((task) => (task.id === updated.id ? updated : task)));
      }

      setDrawerState(null);
      setTaskForm(defaultFormState);
    } catch (err) {
      const apiError = err as ApiError;
      setError(apiError.error || "Failed to save task");
    } finally {
      setIsSaving(false);
    }
  }

  async function onStatusChange(task: Task, nextStatus: Task["status"]) {
    if (!token || task.status === nextStatus) {
      return;
    }

    const previous = task.status;
    setTasks((current) => current.map((item) => (item.id === task.id ? { ...item, status: nextStatus } : item)));

    try {
      await updateTask(token, task.id, { status: nextStatus });
    } catch {
      setTasks((current) => current.map((item) => (item.id === task.id ? { ...item, status: previous } : item)));
      setError("Task update failed and was rolled back.");
    }
  }

  async function onDeleteTask(taskId: string) {
    if (!token) {
      return;
    }

    const previous = tasks;
    setTasks((current) => current.filter((task) => task.id !== taskId));

    try {
      await deleteTask(token, taskId);
    } catch {
      setTasks(previous);
      setError("Delete failed. Task list was restored.");
    }
  }

  return (
    <div className="page-shell">
      <Navbar />

      <main className="content-grid single">
        <section className="panel">
          <p>
            <Link to="/projects">Back to projects</Link>
          </p>
          <h2>{projectName}</h2>

          <div className="stats-row">
            <span>Todo: {groupedCounts.todo}</span>
            <span>In Progress: {groupedCounts.in_progress}</span>
            <span>Done: {groupedCounts.done}</span>
          </div>

          <div className="panel-header">
            <h3>Tasks</h3>
            <button type="button" onClick={openCreateDrawer}>
              New task
            </button>
          </div>

          <div className="filters">
            <label>
              Status filter
              <select
                value={filters.status}
                onChange={(e) => setFilters((current) => ({ ...current, status: e.target.value as FilterState["status"] }))}
              >
                <option value="">All</option>
                <option value="todo">Todo</option>
                <option value="in_progress">In progress</option>
                <option value="done">Done</option>
              </select>
            </label>

            <label>
              Assignee filter
              <input
                placeholder="Assignee UUID"
                value={filters.assignee}
                onChange={(e) => setFilters((current) => ({ ...current, assignee: e.target.value }))}
              />
            </label>
          </div>

          {isLoading ? <p>Loading project...</p> : null}
          {error ? <p className="error-text">{error}</p> : null}

          {!isLoading && !error && tasks.length === 0 ? <p>No tasks yet for this project.</p> : null}

          <ul className="task-list">
            {tasks.map((task) => (
              <li key={task.id}>
                <div>
                  <h4>{task.title}</h4>
                  <p>
                    Priority: {task.priority} | Due: {task.due_date || "-"}
                  </p>
                  <p>Assignee: {task.assignee_id || "Unassigned"}</p>
                  {task.description ? <p>{task.description}</p> : null}
                </div>

                <div className="task-actions">
                  <select value={task.status} onChange={(e) => void onStatusChange(task, e.target.value as Task["status"])}>
                    <option value="todo">Todo</option>
                    <option value="in_progress">In progress</option>
                    <option value="done">Done</option>
                  </select>
                  <button type="button" onClick={() => openEditDrawer(task)}>
                    Edit
                  </button>
                  <button type="button" onClick={() => void onDeleteTask(task.id)}>
                    Delete
                  </button>
                </div>
              </li>
            ))}
          </ul>
        </section>
      </main>

      {drawerState ? (
        <div className="drawer-backdrop" onClick={closeDrawer}>
          <aside className="drawer" onClick={(e) => e.stopPropagation()}>
            <div className="drawer-header">
              <h3>{drawerState.mode === "create" ? "Create task" : "Edit task"}</h3>
              <button type="button" onClick={closeDrawer}>
                Close
              </button>
            </div>

            <form onSubmit={onSubmitTaskForm} className="form-grid">
              <label>
                Title
                <input
                  value={taskForm.title}
                  onChange={(e) => setTaskForm((current) => ({ ...current, title: e.target.value }))}
                  required
                />
              </label>

              <label>
                Description
                <textarea
                  rows={3}
                  value={taskForm.description}
                  onChange={(e) => setTaskForm((current) => ({ ...current, description: e.target.value }))}
                />
              </label>

              <label>
                Status
                <select
                  value={taskForm.status}
                  onChange={(e) => setTaskForm((current) => ({ ...current, status: e.target.value as Task["status"] }))}
                >
                  <option value="todo">Todo</option>
                  <option value="in_progress">In progress</option>
                  <option value="done">Done</option>
                </select>
              </label>

              <label>
                Priority
                <select
                  value={taskForm.priority}
                  onChange={(e) => setTaskForm((current) => ({ ...current, priority: e.target.value as Task["priority"] }))}
                >
                  <option value="low">Low</option>
                  <option value="medium">Medium</option>
                  <option value="high">High</option>
                </select>
              </label>

              <label>
                Assignee ID
                <input
                  value={taskForm.assigneeId}
                  onChange={(e) => setTaskForm((current) => ({ ...current, assigneeId: e.target.value }))}
                  placeholder="UUID"
                />
              </label>

              <label>
                Due date
                <input
                  type="date"
                  value={taskForm.dueDate}
                  onChange={(e) => setTaskForm((current) => ({ ...current, dueDate: e.target.value }))}
                />
              </label>

              <div className="drawer-footer">
                <button type="submit" disabled={isSaving}>
                  {isSaving ? "Saving..." : drawerState.mode === "create" ? "Create task" : "Save changes"}
                </button>
              </div>
            </form>
          </aside>
        </div>
      ) : null}
    </div>
  );
}
