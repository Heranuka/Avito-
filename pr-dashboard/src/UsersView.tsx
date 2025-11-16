// src/UsersView.tsx
import { useState } from "react";
import { api } from "./api";
import type { User, PullRequestShort } from "./api";
import { Section, useField } from "./App";

export function UsersView() {
  const name = useField("");
  const teamId = useField("");
  const isActiveCreate = useField("true");

  const uId = useField("");
  const isActive = useField("true");

  const [created, setCreated] = useState<User | null>(null);
  const [updatedUser, setUpdatedUser] = useState<User | null>(null);
  const [reviews, setReviews] = useState<PullRequestShort[]>([]);
  const [error, setError] = useState("");

  async function create() {
    setError("");
    setCreated(null);
    try {
      const user = await api.createUser(
        name.v,
        teamId.v,
        isActiveCreate.v === "true",
      );
      setCreated(user);
    } catch (e: any) {
      setError(e.message);
    }
  }

  async function setActive() {
    setError("");
    setUpdatedUser(null);
    try {
      const user = await api.setUserActive(uId.v, isActive.v === "true");
      setUpdatedUser(user);
    } catch (e: any) {
      setError(e.message);
    }
  }

  async function loadReviews() {
    setError("");
    setReviews([]);
    try {
      const resp = await api.getUserReview(uId.v);
      setReviews(resp.pull_requests);
    } catch (e: any) {
      setError(e.message);
    }
  }

  return (
    <>
      <Section title="Create user">
        <input placeholder="name" {...name.bind} />
        <input placeholder="team_id" {...teamId.bind} />
        <select {...isActiveCreate.bind}>
          <option value="true">is_active=true</option>
          <option value="false">is_active=false</option>
        </select>
        <button onClick={create}>Create</button>
        {created && <pre>{JSON.stringify(created, null, 2)}</pre>}
      </Section>

      <Section title="Set user is_active">
        <input placeholder="user_id" {...uId.bind} />
        <select {...isActive.bind}>
          <option value="true">is_active=true</option>
          <option value="false">is_active=false</option>
        </select>
        <button onClick={setActive}>Set</button>
        {updatedUser && <pre>{JSON.stringify(updatedUser, null, 2)}</pre>}
      </Section>

      <Section title="Get user review PRs">
        <input placeholder="user_id" {...uId.bind} />
        <button onClick={loadReviews}>Load PRs</button>
        {reviews.length > 0 && (
          <ul>
            {reviews.map((pr) => (
              <li key={pr.pull_request_id}>
                {pr.pull_request_name} ({pr.pull_request_id}) – {pr.status}
              </li>
            ))}
          </ul>
        )}
      </Section>

      {error && <p style={{ color: "red" }}>{error}</p>}
    </>
  );
}
