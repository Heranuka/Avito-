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
    const d: any = data;
    const msg =
      d?.error?.message ||
      d?.error?.code ||
      d?.message ||
      d?.error ||
      `${res.status}`;
    throw new Error(msg);
  }
  return data as T;
}

export type UUID = string;

// OpenAPI DTO

export interface TeamMember {
  user_id: UUID;
  username: string;
  is_active: boolean;
}

export interface Team {
  team_name: string;
  members: TeamMember[];
}

export interface User {
  user_id: UUID;
  username: string;
  team_name: string;
  is_active: boolean;
}

export interface PullRequest {
  pull_request_id: UUID;
  pull_request_name: string;
  author_id: UUID;
  status: string; // OPEN | MERGED
  assigned_reviewers: UUID[];
  createdAt: string;
  mergedAt?: string;
}

export interface PullRequestShort {
  pull_request_id: UUID;
  pull_request_name: string;
  author_id: UUID;
  status: string;
}

export interface PullRequestResponse {
  pr: PullRequest;
}

export interface ReassignResponse {
  pr: PullRequest;
  replaced_by: UUID;
}

export interface TeamResponse {
  team: Team;
}

export interface SetIsActiveResponse {
  user: User;
}

export interface GetReviewResponse {
  user_id: UUID;
  pull_requests: PullRequestShort[];
}

// доменная форма юзера из legacy-ручек /users/
interface LegacyUser {
  id: UUID;
  name: string;
  is_active: boolean;
  team_id: UUID;
  created_at: string;
  updated_at: string;
}

export const api = {
  // PRs (OpenAPI: /pullRequest/*)

  createPR: (title: string, author_id: UUID) => {
    const pull_request_id = crypto.randomUUID();
    return http<PullRequestResponse>("/pullRequest/create", {
      method: "POST",
      body: JSON.stringify({
        pull_request_id,
        pull_request_name: title,
        author_id,
      }),
    }).then((r) => r.pr);
  },

  mergePR: (pull_request_id: UUID) =>
    http<PullRequestResponse>("/pullRequest/merge", {
      method: "POST",
      body: JSON.stringify({ pull_request_id }),
    }).then((r) => r.pr),

  reassignPR: (pull_request_id: UUID, old_user_id: UUID) =>
    http<ReassignResponse>("/pullRequest/reassign", {
      method: "POST",
      body: JSON.stringify({ pull_request_id, old_user_id }),
    }),

  // Teams (OpenAPI: /team/*)

  createTeam: (team_name: string, members: TeamMember[] = []) =>
    http<TeamResponse>("/team/add", {
      method: "POST",
      body: JSON.stringify({ team_name, members }),
    }).then((r) => r.team),

  getTeamByName: (team_name: string) =>
    http<Team>(`/team/get?team_name=${encodeURIComponent(team_name)}`),

  // Users (OpenAPI + legacy: /users/*)

  // legacy: создание пользователя для dev/pr-dashboard
  createUser: (name: string, team_id: UUID, is_active = true) =>
    http<LegacyUser>("/users/", {
      method: "POST",
      body: JSON.stringify({ name, team_id, is_active }),
    }).then< User >((u) => ({
      user_id: u.id,
      username: u.name,
      team_name: "", // backend здесь не возвращает имя команды
      is_active: u.is_active,
    })),

  // legacy: получить пользователя по id (если нужно)
  getUser: (user_id: UUID) =>
    http<LegacyUser>(`/users/${user_id}`).then<User>((u) => ({
      user_id: u.id,
      username: u.name,
      team_name: "",
      is_active: u.is_active,
    })),

  // OpenAPI: /users/setIsActive
  setUserActive: (user_id: UUID, is_active: boolean) =>
    http<SetIsActiveResponse>("/users/setIsActive", {
      method: "POST",
      body: JSON.stringify({ user_id, is_active }),
    }).then((r) => r.user),

  // OpenAPI: /users/getReview
  getUserReview: (user_id: UUID) =>
    http<GetReviewResponse>(
      `/users/getReview?user_id=${encodeURIComponent(user_id)}`,
    ),
};
