// src/UsersView.tsx
import { useState } from "react";
import { api } from "./api";
import type { User } from "./api";
import { Section, useField } from "./App";

export function UsersView() {
  const name = useField("");
  const teamId = useField("");
  const isActive = useField("true");
  const uId = useField("");
  const [created, setCreated] = useState<User | null>(null);
  const [user, setUser] = useState<User | null>(null);
  const [error, setError] = useState("");

  async function create() {
    setError("");
    try {
      setCreated(await api.createUser(name.v, teamId.v, isActive.v === "true"));
    } catch (e: any) {
      setError(e.message);
    }
  }

  async function load() {
    setError("");
    try {
      setUser(await api.getUser(uId.v));
    } catch (e: any) {
      setError(e.message);
    }
  }

  return (
    <>
      <Section title="Create user">
        <input placeholder="name" {...name.bind} />
        <input placeholder="team_id" {...teamId.bind} />
        <select {...isActive.bind}>
          <option value="true">is_active=true</option>
          <option value="false">is_active=false</option>
        </select>
        <button onClick={create}>Create</button>
        {created && <pre>{JSON.stringify(created, null, 2)}</pre>}
      </Section>

      <Section title="Get user">
        <input placeholder="user id" {...uId.bind} />
        <button onClick={load}>Get</button>
        {user && <pre>{JSON.stringify(user, null, 2)}</pre>}
      </Section>

      {error && <p style={{ color: "red" }}>{error}</p>}
    </>
  );
}
