// src/TeamsView.tsx
import { useState } from "react";
import { api } from "./api";
import type { Team, User } from "./api";
import { Section, useField } from "./App";

export function TeamsView() {
  const name = useField("");
  const tId = useField("");
  const tName = useField("");
  const [created, setCreated] = useState<Team | null>(null);
  const [team, setTeam] = useState<Team | null>(null);
  const [byName, setByName] = useState<Team | null>(null);
  const [activeUsers, setActiveUsers] = useState<User[]>([]);
  const [error, setError] = useState("");

  async function create() {
    setError("");
    try { setCreated(await api.createTeam(name.v)); }
    catch (e: any) { setError(e.message); }
  }
  async function getTeam() {
    setError("");
    try { setTeam(await api.getTeam(tId.v)); }
    catch (e: any) { setError(e.message); }
  }
  async function getByName() {
    setError("");
    try { setByName(await api.getTeamByName(tName.v)); }
    catch (e: any) { setError(e.message); }
  }
  async function listActive() {
    setError("");
    try { setActiveUsers(await api.listActiveUsersByTeam(tId.v)); }
    catch (e: any) { setError(e.message); }
  }

  return (
    <>
      <Section title="Create team">
        <input placeholder="name" {...name.bind} />
        <button onClick={create}>Create</button>
        {created && <pre>{JSON.stringify(created, null, 2)}</pre>}
      </Section>

      <Section title="Get team">
        <input placeholder="team id" {...tId.bind} />
        <button onClick={getTeam}>Get</button>
        {team && <pre>{JSON.stringify(team, null, 2)}</pre>}
      </Section>

      <Section title="Get team by name">
        <input placeholder="name" {...tName.bind} />
        <button onClick={getByName}>Get</button>
        {byName && <pre>{JSON.stringify(byName, null, 2)}</pre>}
      </Section>

      <Section title="Active users by team">
        <input placeholder="team id" {...tId.bind} />
        <button onClick={listActive}>List</button>
        <ul>{activeUsers.map((u) => <li key={u.id}>{u.name} ({u.id})</li>)}</ul>
      </Section>

      {error && <p style={{ color: "red" }}>{error}</p>}
    </>
  );
}
