import { FormEvent, useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue
} from "@/components/ui/select";
import { Sheet, SheetContent, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { Textarea } from "@/components/ui/textarea";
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

type TaskStatus = Task["status"];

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

const taskColumns: Array<{ value: TaskStatus; label: string }> = [
  { value: "todo", label: "Todo" },
  { value: "in_progress", label: "In Progress" },
  { value: "done", label: "Done" }
];

function moveTaskInBoard(tasks: Task[], draggedTaskID: string, targetStatus: TaskStatus, targetTaskID?: string): Task[] {
  const draggedTask = tasks.find((task) => task.id === draggedTaskID);
  if (!draggedTask) {
    return tasks;
  }

  if (targetTaskID === draggedTaskID && draggedTask.status === targetStatus) {
    return tasks;
  }

  const remaining = tasks.filter((task) => task.id !== draggedTaskID);
  const updatedDraggedTask: Task = { ...draggedTask, status: targetStatus };

  let insertIndex = remaining.length;
  if (targetTaskID) {
    const targetIndex = remaining.findIndex((task) => task.id === targetTaskID);
    if (targetIndex >= 0) {
      insertIndex = targetIndex;
    }
  } else {
    let lastTargetIndex = -1;
    remaining.forEach((task, index) => {
      if (task.status === targetStatus) {
        lastTargetIndex = index;
      }
    });
    if (lastTargetIndex >= 0) {
      insertIndex = lastTargetIndex + 1;
    }
  }

  const nextTasks = [
    ...remaining.slice(0, insertIndex),
    updatedDraggedTask,
    ...remaining.slice(insertIndex)
  ];

  const unchanged =
    nextTasks.length === tasks.length &&
    nextTasks.every((task, index) => task.id === tasks[index].id && task.status === tasks[index].status);

  return unchanged ? tasks : nextTasks;
}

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
  const [draggingTaskID, setDraggingTaskID] = useState<string | null>(null);
  const [dragOverKey, setDragOverKey] = useState<string | null>(null);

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

  const visibleTasks = useMemo(() => {
    const assigneeFilter = filters.assignee.trim();
    return tasks.filter((task) => {
      if (filters.status && task.status !== filters.status) {
        return false;
      }
      if (assigneeFilter && (task.assignee_id ?? "") !== assigneeFilter) {
        return false;
      }
      return true;
    });
  }, [tasks, filters.assignee, filters.status]);

  const tasksByStatus = useMemo(
    () =>
      visibleTasks.reduce<Record<TaskStatus, Task[]>>(
        (acc, task) => {
          acc[task.status].push(task);
          return acc;
        },
        { todo: [], in_progress: [], done: [] }
      ),
    [visibleTasks]
  );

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

  async function onDropTask(targetStatus: TaskStatus, targetTaskID?: string) {
    if (!token || !draggingTaskID) {
      setDraggingTaskID(null);
      setDragOverKey(null);
      return;
    }

    const previousTasks = tasks;
    const draggedTask = previousTasks.find((task) => task.id === draggingTaskID);
    if (!draggedTask) {
      setDraggingTaskID(null);
      setDragOverKey(null);
      return;
    }

    const nextTasks = moveTaskInBoard(previousTasks, draggingTaskID, targetStatus, targetTaskID);
    setDraggingTaskID(null);
    setDragOverKey(null);

    if (nextTasks === previousTasks) {
      return;
    }

    setTasks(nextTasks);

    if (draggedTask.status === targetStatus) {
      return;
    }

    try {
      await updateTask(token, draggedTask.id, { status: targetStatus });
    } catch {
      setTasks(previousTasks);
      setError("Task move failed and was rolled back.");
    }
  }

  function onTaskDragStart(taskID: string) {
    setDraggingTaskID(taskID);
    setError(null);
  }

  return (
    <div className="page-shell">
      <Navbar />

      <main className="content-grid single">
        <Card>
          <CardHeader className="space-y-4">
            <p>
              <Link to="/projects">Back to projects</Link>
            </p>

            <CardTitle>{projectName}</CardTitle>

            <div className="stats-row">
              <span>Todo: {groupedCounts.todo}</span>
              <span>In Progress: {groupedCounts.in_progress}</span>
              <span>Done: {groupedCounts.done}</span>
            </div>

            <div className="panel-header">
              <h3 className="text-lg font-semibold">Tasks</h3>
              <Button type="button" onClick={openCreateDrawer}>
                New task
              </Button>
            </div>
          </CardHeader>

          <CardContent className="space-y-4">
            <div className="filters">
              <div className="space-y-2">
                <Label>Status filter</Label>
                <Select
                  value={filters.status || "all"}
                  onValueChange={(value) =>
                    setFilters((current) => ({
                      ...current,
                      status: value === "all" ? "" : (value as FilterState["status"])
                    }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue placeholder="All" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">All</SelectItem>
                    <SelectItem value="todo">Todo</SelectItem>
                    <SelectItem value="in_progress">In progress</SelectItem>
                    <SelectItem value="done">Done</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label htmlFor="assignee-filter">Assignee filter</Label>
                <Input
                  id="assignee-filter"
                  placeholder="Assignee UUID"
                  value={filters.assignee}
                  onChange={(e) => setFilters((current) => ({ ...current, assignee: e.target.value }))}
                />
              </div>
            </div>

            {isLoading ? <p>Loading project...</p> : null}
            {error ? (
              <Alert variant="destructive">
                <AlertTitle>Task flow error</AlertTitle>
                <AlertDescription>{error}</AlertDescription>
              </Alert>
            ) : null}

            {!isLoading && !error && tasks.length === 0 ? <p>No tasks yet for this project.</p> : null}

            <p className="text-sm text-muted-foreground">Drag tasks across columns to change status, or within a column to reorder.</p>

            <div className="task-board">
              {taskColumns.map((column) => (
                <section
                  key={column.value}
                  className={`task-column ${dragOverKey === `column:${column.value}` ? "is-drag-over" : ""}`}
                  onDragOver={(event) => {
                    event.preventDefault();
                    if (draggingTaskID) {
                      setDragOverKey(`column:${column.value}`);
                    }
                  }}
                  onDragLeave={() => {
                    setDragOverKey((current) => (current === `column:${column.value}` ? null : current));
                  }}
                  onDrop={(event) => {
                    event.preventDefault();
                    void onDropTask(column.value);
                  }}
                >
                  <header className="task-column-header">
                    <h4>{column.label}</h4>
                    <span>{tasksByStatus[column.value].length}</span>
                  </header>

                  <ul className="task-column-list">
                    {tasksByStatus[column.value].map((task) => (
                      <li
                        key={task.id}
                        draggable
                        className={`task-card ${draggingTaskID === task.id ? "is-dragging" : ""} ${dragOverKey === `task:${task.id}` ? "is-drag-over" : ""}`}
                        onDragStart={() => onTaskDragStart(task.id)}
                        onDragEnd={() => {
                          setDraggingTaskID(null);
                          setDragOverKey(null);
                        }}
                        onDragOver={(event) => {
                          event.preventDefault();
                          if (draggingTaskID && draggingTaskID !== task.id) {
                            setDragOverKey(`task:${task.id}`);
                          }
                        }}
                        onDragLeave={() => {
                          setDragOverKey((current) => (current === `task:${task.id}` ? null : current));
                        }}
                        onDrop={(event) => {
                          event.preventDefault();
                          event.stopPropagation();
                          void onDropTask(column.value, task.id);
                        }}
                      >
                        <div>
                          <h4>{task.title}</h4>
                          <p>
                            Priority: {task.priority} | Due: {task.due_date || "-"}
                          </p>
                          <p>Assignee: {task.assignee_id || "Unassigned"}</p>
                          {task.description ? <p>{task.description}</p> : null}
                        </div>

                        <div className="task-actions">
                          <Select value={task.status} onValueChange={(value) => void onStatusChange(task, value as Task["status"])}>
                            <SelectTrigger className="w-[180px]">
                              <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                              <SelectItem value="todo">Todo</SelectItem>
                              <SelectItem value="in_progress">In progress</SelectItem>
                              <SelectItem value="done">Done</SelectItem>
                            </SelectContent>
                          </Select>
                          <Button type="button" variant="outline" onClick={() => openEditDrawer(task)}>
                            Edit
                          </Button>
                          <Button type="button" variant="destructive" onClick={() => void onDeleteTask(task.id)}>
                            Delete
                          </Button>
                        </div>
                      </li>
                    ))}
                  </ul>

                  {tasksByStatus[column.value].length === 0 ? <p className="task-column-empty">Drop tasks here.</p> : null}
                </section>
              ))}
            </div>
          </CardContent>
        </Card>
      </main>

      <Sheet
        open={drawerState !== null}
        onOpenChange={(open) => {
          if (!open) {
            closeDrawer();
          }
        }}
      >
        {drawerState ? (
          <SheetContent side="right" className="overflow-y-auto sm:max-w-[480px]">
            <SheetHeader>
              <SheetTitle>{drawerState.mode === "create" ? "Create task" : "Edit task"}</SheetTitle>
            </SheetHeader>

            <form onSubmit={onSubmitTaskForm} className="form-grid mt-6">
              <div className="space-y-2">
                <Label htmlFor="task-title">Title</Label>
                <Input
                  id="task-title"
                  value={taskForm.title}
                  onChange={(e) => setTaskForm((current) => ({ ...current, title: e.target.value }))}
                  required
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="task-description">Description</Label>
                <Textarea
                  id="task-description"
                  rows={3}
                  value={taskForm.description}
                  onChange={(e) => setTaskForm((current) => ({ ...current, description: e.target.value }))}
                />
              </div>

              <div className="space-y-2">
                <Label>Status</Label>
                <Select
                  value={taskForm.status}
                  onValueChange={(value) => setTaskForm((current) => ({ ...current, status: value as Task["status"] }))}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="todo">Todo</SelectItem>
                    <SelectItem value="in_progress">In progress</SelectItem>
                    <SelectItem value="done">Done</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label>Priority</Label>
                <Select
                  value={taskForm.priority}
                  onValueChange={(value) => setTaskForm((current) => ({ ...current, priority: value as Task["priority"] }))}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="low">Low</SelectItem>
                    <SelectItem value="medium">Medium</SelectItem>
                    <SelectItem value="high">High</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-2">
                <Label htmlFor="task-assignee">Assignee ID</Label>
                <Input
                  id="task-assignee"
                  value={taskForm.assigneeId}
                  onChange={(e) => setTaskForm((current) => ({ ...current, assigneeId: e.target.value }))}
                  placeholder="UUID"
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="task-due-date">Due date</Label>
                <Input
                  id="task-due-date"
                  type="date"
                  value={taskForm.dueDate}
                  onChange={(e) => setTaskForm((current) => ({ ...current, dueDate: e.target.value }))}
                />
              </div>

              <div className="drawer-footer">
                <Button type="submit" disabled={isSaving}>
                  {isSaving ? "Saving..." : drawerState.mode === "create" ? "Create task" : "Save changes"}
                </Button>
              </div>
            </form>
          </SheetContent>
        ) : null}
      </Sheet>
    </div>
  );
}
