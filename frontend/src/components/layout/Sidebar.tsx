import { NavLink } from "react-router-dom";

const items = [
  { to: "/app/overview", label: "总览" },
  { to: "/app/projects", label: "项目" },
  { to: "/app/workspace", label: "工作区" },
  { to: "/app/operations", label: "运维" }
];

export function Sidebar() {
  return (
    <aside className="sidebar">
      <div className="sidebar-brand">
        <p className="eyebrow">项目门户</p>
        <h1>文件系统</h1>
      </div>
      <nav className="sidebar-nav" aria-label="主导航">
        {items.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            className={({ isActive }) => (isActive ? "nav-link nav-link-active" : "nav-link")}
          >
            {item.label}
          </NavLink>
        ))}
      </nav>
    </aside>
  );
}