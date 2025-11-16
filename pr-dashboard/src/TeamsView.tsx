// src/TeamsView.tsx
import { useState } from "react";
import { api } from "./api";
import type { Team } from "./api";
import { Section, useField } from "./App";

export function TeamsView() {
  const teamName = useField("");
  const [created, setCreated] = useState<Team | null>(null);
  const [loaded, setLoaded] = useState<Team | null>(null);
  const [error, setError] = useState("");

  async function create() {
    setError("");
    setCreated(null);
    try {
      // создаём команду без явного списка участников
      const team = await api.createTeam(teamName.v);
      setCreated(team);
    } catch (e: any) {
      setError(e.message);
    }
  }

  async function getByName() {
    setError("");
    setLoaded(null);
    try {
      const team = await api.getTeamByName(teamName.v);
      setLoaded(team);
    } catch (e: any) {
      setError(e.message);
    }
  }

  return (
    <>
      <Section title="Create team">
        <input placeholder="team_name" {...teamName.bind} />
        <button onClick={create}>Create</button>
        {created && <pre>{JSON.stringify(created, null, 2)}</pre>}
      </Section>

      <Section title="Get team by name">
        <input placeholder="team_name" {...teamName.bind} />
        <button onClick={getByName}>Get</button>
        {loaded && <pre>{JSON.stringify(loaded, null, 2)}</pre>}
      </Section>

      {error && <p style={{ color: "red" }}>{error}</p>}
    </>
  );
}
