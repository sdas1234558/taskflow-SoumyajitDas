import { Link, useNavigate } from "react-router-dom";
import { useAuth } from "../features/auth/auth-context";

export function Navbar() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  return (
    <header className="navbar">
      <Link to="/projects" className="brand">
        TaskFlow
      </Link>
      <div className="navbar-right">
        <span>{user?.name ?? "Unknown User"}</span>
        <button
          type="button"
          onClick={() => {
            logout();
            navigate("/login", { replace: true });
          }}
        >
          Logout
        </button>
      </div>
    </header>
  );
}
