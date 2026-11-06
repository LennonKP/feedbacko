import type {
  Category,
  Client,
  ClientArea,
  Post,
  PostFilters,
  Review,
  Session,
} from "./types";

let requestTeam = "";
export function setRequestTeam(team: string) {
  requestTeam = team;
}

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response;
  try {
    const headers = new Headers(init?.headers);
    headers.set("Accept", "application/vnd.feedbacko.v1+json");
    if (requestTeam) headers.set("X-Feedbacko-Team", requestTeam);
    if (!(init?.body instanceof FormData))
      headers.set("Content-Type", "application/json");
    response = await fetch(path, { ...init, credentials: "include", headers });
  } catch {
    throw new Error(
      "Não foi possível conectar ao servidor. Verifique sua internet e tente novamente.",
    );
  }
  if (!response.ok) {
    const body = (await response.json().catch(() => ({}))) as {
      error?: string;
      erro?: string;
    };
    throw new Error(
      body.error ||
        body.erro ||
        "Algo deu errado. Tente novamente em instantes.",
    );
  }
  if (response.status === 204) return undefined as T;
  return response.json();
}

interface PresignedUpload {
  temporaryKey: string;
  ticket: string;
  url: string;
  contentType: string;
  size: number;
  expiresAt: string;
}

async function putFile(upload: PresignedUpload, file: File) {
  let response: Response;
  try {
    response = await fetch(upload.url, {
      method: "PUT",
      headers: { "Content-Type": upload.contentType },
      body: file,
    });
  } catch {
    throw new Error(
      `Não foi possível enviar “${file.name}”. Verifique sua internet e tente novamente.`,
    );
  }
  if (!response.ok)
    throw new Error(
      `O envio de “${file.name}” falhou. Tente selecionar os arquivos novamente.`,
    );
}

async function uploadFiles(
  files: File[],
  onProgress?: (sent: number, total: number) => void,
) {
  if (files.length === 0) return [] as PresignedUpload[];
  const { uploads } = await request<{ uploads: PresignedUpload[] }>(
    "/api/uploads",
    {
      method: "POST",
      body: JSON.stringify({
        files: files.map((file) => ({
          contentType: file.type,
          size: file.size,
        })),
      }),
    },
  );
  let sent = 0;
  await Promise.all(
    uploads.map(async (upload, index) => {
      await putFile(upload, files[index]);
      sent += 1;
      onProgress?.(sent, uploads.length);
    }),
  );
  return uploads;
}

function uploadPayload(upload: PresignedUpload) {
  return {
    temporaryKey: upload.temporaryKey,
    ticket: upload.ticket,
    contentType: upload.contentType,
    size: upload.size,
  };
}

function query(values: object) {
  const params = new URLSearchParams();
  Object.entries(values).forEach(([key, value]) => {
    if (typeof value === "string" && value) params.set(key, value);
  });
  const result = params.toString();
  return result ? `?${result}` : "";
}

export const api = {
  session: () => request<Session>("/api/auth/session"),
  login: (email: string, password: string) =>
    request<Session>("/api/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),
  logout: () => request<void>("/api/auth/logout", { method: "POST" }),
  clients: () => request<{ clients: Client[] }>("/api/clients"),
  categories: () => request<{ categories: Category[] }>("/api/categories"),
  createCategory: (name: string) =>
    request<Category>("/api/categories", {
      method: "POST",
      body: JSON.stringify({ name }),
    }),
  client: (clientId: string) =>
    request<Client>(`/api/clients/${encodeURIComponent(clientId)}`),
  createClient: (data: { name: string; contact: string }) =>
    request<Client>("/api/clients", {
      method: "POST",
      body: JSON.stringify(data),
    }),
  updateClient: (clientId: string, data: { name: string; contact: string }) =>
    request<Client>(`/api/clients/${encodeURIComponent(clientId)}`, {
      method: "PUT",
      body: JSON.stringify(data),
    }),
  deleteClient: (clientId: string) =>
    request<void>(`/api/clients/${encodeURIComponent(clientId)}`, {
      method: "DELETE",
    }),
  shareClient: (clientId: string) =>
    request<{ link: string }>(
      `/api/clients/${encodeURIComponent(clientId)}/share`,
      { method: "POST" },
    ),
  clientArea: (token: string) =>
    request<ClientArea>(`/api/client-areas/${encodeURIComponent(token)}`),
  clientAreaReview: (token: string, postId: string) =>
    request<Review>(
      `/api/client-areas/${encodeURIComponent(token)}/posts/${encodeURIComponent(postId)}`,
    ),
  posts: (filters: PostFilters) =>
    request<{ posts: Post[] }>(`/api/posts${query(filters)}`),
  post: (postId: string) =>
    request<Post>(`/api/posts/${encodeURIComponent(postId)}`),
  deletePost: (postId: string) =>
    request<void>(`/api/posts/${encodeURIComponent(postId)}`, {
      method: "DELETE",
    }),
  createPost: (
    data: {
      clientId: string;
      categoryId: string;
      title: string;
      deliveryAt: string;
      description: string;
      pieces: { file: File; description: string }[];
    },
    onProgress?: (sent: number, total: number) => void,
  ) =>
    uploadFiles(
      data.pieces.map((piece) => piece.file),
      onProgress,
    ).then((uploads) =>
      request<Post>("/api/posts", {
        method: "POST",
        body: JSON.stringify({
          clientId: data.clientId,
          title: data.title,
          categoryId: data.categoryId,
          deliveryAt: data.deliveryAt,
          description: data.description,
          pieces: uploads.map((upload, index) => ({
            ...uploadPayload(upload),
            description: data.pieces[index].description,
          })),
        }),
      }),
    ),
  updatePost: (
    postId: string,
    data: {
      title: string;
      description: string;
      categoryId: string;
      deliveryAt: string;
    },
  ) =>
    request<Post>(`/api/posts/${encodeURIComponent(postId)}`, {
      method: "PUT",
      body: JSON.stringify(data),
    }),
  addPieces: async (postId: string, files: File[]) => {
    const uploads = await uploadFiles(files);
    return request<Post>(`/api/posts/${encodeURIComponent(postId)}/pieces`, {
      method: "POST",
      body: JSON.stringify({
        pieces: uploads.map((upload) => ({
          ...uploadPayload(upload),
          description: "",
        })),
      }),
    });
  },
  updatePiece: async (
    postId: string,
    pieceId: string,
    description: string,
    file?: File,
  ) => {
    const [upload] = file ? await uploadFiles([file]) : [];
    return request<Post>(
      `/api/posts/${encodeURIComponent(postId)}/pieces/${encodeURIComponent(pieceId)}`,
      {
        method: "PUT",
        body: JSON.stringify({
          description,
          replacement: upload ? uploadPayload(upload) : undefined,
        }),
      },
    );
  },
  removePiece: (postId: string, pieceId: string) =>
    request<Post>(
      `/api/posts/${encodeURIComponent(postId)}/pieces/${encodeURIComponent(pieceId)}`,
      { method: "DELETE" },
    ),
  submitReview: (postId: string) =>
    request<Post>(`/api/posts/${encodeURIComponent(postId)}/submit-review`, {
      method: "POST",
    }),
  withdrawReview: (postId: string) =>
    request<Post>(`/api/posts/${encodeURIComponent(postId)}/withdraw-review`, {
      method: "POST",
    }),
  clientAreaComment: (
    token: string,
    postId: string,
    pieceId: string,
    author: string,
    text: string,
    parentId?: string,
  ) =>
    request<Review>(
      `/api/client-areas/${encodeURIComponent(token)}/posts/${encodeURIComponent(postId)}/pieces/${encodeURIComponent(pieceId)}/comments`,
      {
        method: "POST",
        body: JSON.stringify({ author, text, parentId }),
      },
    ),
  clientAreaResolveComment: (
    token: string,
    postId: string,
    pieceId: string,
    commentId: string,
    resolved: boolean,
  ) =>
    request<Review>(
      `/api/client-areas/${encodeURIComponent(token)}/posts/${encodeURIComponent(postId)}/pieces/${encodeURIComponent(pieceId)}/comments/${encodeURIComponent(commentId)}/resolution`,
      {
        method: "PUT",
        body: JSON.stringify({ resolved }),
      },
    ),
  clientAreaDecide: (
    token: string,
    postId: string,
    pieceId: string,
    decision: "approved" | "changes_requested",
  ) =>
    request<Review>(
      `/api/client-areas/${encodeURIComponent(token)}/posts/${encodeURIComponent(postId)}/pieces/${encodeURIComponent(pieceId)}/decision`,
      {
        method: "PUT",
        body: JSON.stringify({ decision }),
      },
    ),
};
