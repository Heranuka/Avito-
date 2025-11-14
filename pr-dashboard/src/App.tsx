import React, { useState } from "react";
import { PRsView } from "./PRsView";
import { TeamsView } from "./TeamsView";
import { UsersView } from "./UsersView";

export function useField<T = string>(init: T) {
  const [v, setV] = useState<T>(init);
  return { v, set: setV, bind: { value: v as any, onChange: (e: any) => setV(e.target.value) } };
}

export function Section(props: { title: string; children?: React.ReactNode }) {
  return (
    <section style={{ border: "1px solid #ddd", padding: 12, marginBottom: 16 }}>
      <h3>{props.title}</h3>
      {props.children}
    </section>
  );
}

type Tab = "prs" | "teams" | "users";

export default function App() {
  const [tab, setTab] = useState<Tab>("prs");
  return (
    <div style={{ fontFamily: "sans-serif", margin: 20 }}>
      <h1>Dashboard</h1>
      <nav style={{ display: "flex", gap: 12, marginBottom: 16 }}>
        <button onClick={() => setTab("prs")}>PRs</button>
        <button onClick={() => setTab("teams")}>Teams</button>
        <button onClick={() => setTab("users")}>Users</button>
      </nav>
      {tab === "prs" && <PRsView />}
      {tab === "teams" && <TeamsView />}
      {tab === "users" && <UsersView />}
    </div>
  );
}
