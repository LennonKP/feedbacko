export type Decision = "pending" | "approved" | "changes_requested";
export type Status = "draft" | "in_review" | "approved" | "changes_requested";

export interface Comment {
  id: string;
  author: string;
  authorRole: "client" | "designer";
  parentId?: string;
  text: string;
  resolved: boolean;
  createdAt: string;
}

export interface Piece {
  id: string;
  position: number;
  mediaPath: string;
  mediaType: string;
  description?: string;
  decision: Decision;
  comments: Comment[];
}

export interface Category {
  id: string;
  name: string;
  createdAt: string;
}

export interface Client {
  id: string;
  name: string;
  contact?: string;
  postCount: number;
  createdAt: string;
}

export interface Post {
  cycle?: "draft" | "sent" | "closed";
  approvalStatus?: Decision;
  id: string;
  clientId: string;
  clientName: string;
  title: string;
  description?: string;
  categoryId: string;
  categoryName: string;
  status: Status;
  createdAt: string;
  deliveryAt: string;
  updatedAt: string;
  pieces: Piece[];
}

export interface Review {
  id: string;
  clientName: string;
  title: string;
  description?: string;
  categoryName: string;
  status: Status;
  updatedAt: string;
  pieces: Piece[];
}

export interface ClientAreaPost {
  id: string;
  title: string;
  description?: string;
  categoryName: string;
  status: Status;
  coverMedia?: string;
  coverType?: string;
  pieceCount: number;
  deliveryAt: string;
  updatedAt: string;
}

export interface ClientArea {
  clientName: string;
  posts: ClientAreaPost[];
}

export interface Session {
  user: { id: string; name: string; email: string };
  workspace: {
    id: string;
    name: string;
    role: "owner" | "creator" | "reviewer";
    canWrite: boolean;
  };
}

export type View =
  | "all"
  | "needs_action"
  | "waiting_client"
  | "upcoming"
  | "overdue"
  | "approved";

export interface PostFilters {
  clientId?: string;
  view?: View;
  categoryId?: string;
  createdFrom?: string;
  createdTo?: string;
  deliveryFrom?: string;
  deliveryTo?: string;
}
