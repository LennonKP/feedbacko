import { request } from "../../shared/api";
import type { Post, Session } from "../../shared/types";
export type Role = "owner" | "creator" | "reviewer";
export interface Team {
  id: string;
  name: string;
  role: Role;
  ownerId: string;
}
export interface Member {
  id: string;
  name: string;
  email: string;
  role: Role;
}
export interface Account {
  plan: { code: string; title: string; maxTeams: number } | null;
  ownedTeams: number;
  canCreate: boolean;
  endsAt: string | null;
}
export interface Invitation {
  id: string;
  teamId: string;
  teamName: string;
  inviter: string;
  email: string;
  role: Role;
  status: string;
  expiresAt: string;
  sentAt: string | null;
}
export interface Round {
  id: string;
  number: number;
  policy: string;
  visibility: string;
  post: Post;
  result: "pending" | "approved" | "changes_requested";
  createdAt: string;
  closedAt: string | null;
  participants: {
    id: string;
    name: string;
    required: boolean;
    active: boolean;
  }[];
  decisions: {
    sequence: number;
    userId: string;
    author: string;
    decision: string;
    reason: string;
    createdAt: string;
  }[];
  comments: {
    id: string;
    pieceId: string;
    author: string;
    text: string;
    createdAt: string;
  }[];
}
export interface RoundInput {
  policy: "all" | "specific";
  approvers: string[];
  visibility: "team" | "specific";
  viewers: string[];
}
const send = (body: unknown, method = "POST") => ({
  method,
  body: JSON.stringify(body),
});
export const teamsApi = {
  teams: () => request<{ teams: Team[] }>("/api/teams"),
  account: () => request<Account>("/api/account/plan"),
  create: (name: string) => request<Team>("/api/teams", send({ name })),
  select: (id: string) => request<Session>(`/api/teams/${id}/select`, send({})),
  members: (id: string) =>
    request<{ members: Member[] }>(`/api/teams/${id}/members`),
  remove: (id: string, user: string) =>
    request<void>(`/api/teams/${id}/members/${user}`, { method: "DELETE" }),
  invitations: (id: string) =>
    request<{ invitations: Invitation[] }>(`/api/teams/${id}/invitations`),
  invite: (id: string, email: string, role: string) =>
    request<Invitation>(`/api/teams/${id}/invitations`, send({ email, role })),
  revoke: (id: string, invitation: string) =>
    request<void>(`/api/teams/${id}/invitations/${invitation}`, {
      method: "DELETE",
    }),
  preview: (token: string) =>
    request<Invitation>("/api/invitations/preview", send({ token })),
  accept: (token: string, name = "", password = "") =>
    request<Session>(
      "/api/invitations/accept",
      send({ token, name, password }),
    ),
  posts: () => request<{ posts: Post[] }>("/api/team-posts"),
  rounds: (id: string) =>
    request<{ rounds: Round[] }>(`/api/team-posts/${id}/rounds`),
  start: (id: string, input: RoundInput) =>
    request<Round>(`/api/team-posts/${id}/rounds`, send(input)),
  cycle: (id: string, cycle: string) =>
    request<void>(`/api/team-posts/${id}/cycle`, send({ cycle }, "PUT")),
  decide: (id: string, decision: string, reason: string) =>
    request<void>(`/api/rounds/${id}/decisions`, send({ decision, reason })),
  comment: (id: string, pieceId: string, text: string) =>
    request<void>(`/api/rounds/${id}/comments`, send({ pieceId, text })),
};
export const roleLabel: Record<Role, string> = {
  owner: "Dono",
  creator: "Criador",
  reviewer: "Revisor",
};
