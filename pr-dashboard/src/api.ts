// src/api.ts
export const BASE_URL = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

async function http<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    headers: { "Content-Type": "application/json", ...(init?.headers || {}) },
    ...init,
  });
  const isJson = res.headers.get("content-type")?.includes("application/json");
  const data = isJson ? await res.json() : undefined;
  if (!res.ok) {
    const msg = (data && (data.error || data.message)) || `${res.status}`;
    throw new Error(msg);
  }
  return data as T;
}

export type UUID = string;

export interface Team { id: UUID; name: string; created_at: string }
export interface User { id: UUID; name: string; is_active: boolean; team_id: UUID; created_at: string; updated_at: string }
export interface PullRequest { id: UUID; title: string; author_id: UUID; status: string; need_more_reviewers: boolean; created_at: string; updated_at: string }
export interface PRReviewer { pr_id: UUID; reviewer_id: UUID }

export const api = {
  // PRs
  createPR: (title: string, author_id: UUID) =>
    http<PullRequest>("/prs/", { method: "POST", body: JSON.stringify({ title, author_id }) }),
  getPR: (id: UUID) => http<PullRequest>(`/prs/${id}`),
  updatePR: (id: UUID, patch: { title?: string; need_more_reviewers?: boolean }) =>
    http<PullRequest>(`/prs/${id}`, { method: "PUT", body: JSON.stringify(patch) }),
  mergePR: (id: UUID) => http<PullRequest>(`/prs/${id}/merge`, { method: "POST" }),

  // Reviewers
  listReviewers: (id: UUID) => http<PRReviewer[]>(`/prs/${id}/reviewers`),
  countReviewers: (id: UUID) => http<{ count: number }>(`/prs/${id}/reviewers/count`),
  addReviewer: (id: UUID, reviewer_id: UUID) =>
    http<void>(`/prs/${id}/reviewers`, { method: "POST", body: JSON.stringify({ reviewer_id }) }),
  removeReviewer: (id: UUID, reviewer_id: UUID) =>
    http<void>(`/prs/${id}/reviewers/${reviewer_id}`, { method: "DELETE" }),

  // Teams
  createTeam: (name: string) =>
    http<Team>("/teams/", { method: "POST", body: JSON.stringify({ name }) }),
  getTeam: (id: UUID) => http<Team>(`/teams/${id}`),
  getTeamByName: (name: string) => http<Team>(`/teams/by-name?name=${encodeURIComponent(name)}`),
  listActiveUsersByTeam: (id: UUID) => http<User[]>(`/teams/${id}/users/active`),

  // Users
  createUser: (name: string, team_id: UUID, is_active = true) =>
    http<User>("/users/", { method: "POST", body: JSON.stringify({ name, team_id, is_active }) }),
  getUser: (id: UUID) => http<User>(`/users/${id}`),
};
