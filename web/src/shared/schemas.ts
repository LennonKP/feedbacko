import { z } from "zod";

export const loginSchema = z.object({
  email: z.email("Informe um e-mail válido."),
  password: z.string().min(6, "A senha deve ter pelo menos 6 caracteres."),
});

export const clientSchema = z.object({
  name: z.string().trim().min(2, "Informe o nome do cliente."),
  contact: z.string(),
});

export const categorySchema = z.object({
  name: z
    .string()
    .trim()
    .min(2, "Informe pelo menos 2 caracteres.")
    .max(80, "A categoria pode ter no máximo 80 caracteres."),
});

export const postSchema = z.object({
  clientId: z.string().min(1, "Selecione um cliente."),
  title: z.string().trim().min(2, "Informe o título do post."),
  categoryId: z.string().min(1, "Selecione uma categoria."),
  deliveryAt: z.iso.date("Informe a data de entrega."),
  description: z
    .string()
    .max(5000, "A descrição pode ter no máximo 5.000 caracteres."),
  pieces: z
    .array(
      z.object({
        file: z.instanceof(File),
        description: z
          .string()
          .max(
            2000,
            "A descrição da peça pode ter no máximo 2.000 caracteres.",
          ),
      }),
    )
    .max(10, "A entrega pode ter no máximo 10 arquivos.")
    .refine(
      (pieces) =>
        pieces.every(({ file }) =>
          [
            "image/avif",
            "image/gif",
            "image/jpeg",
            "image/png",
            "image/webp",
            "video/mp4",
            "video/webm",
            "video/quicktime",
          ].includes(file.type.toLowerCase()),
        ),
      "Envie imagens PNG, JPG, WebP, GIF ou AVIF, ou vídeos MP4, WebM ou MOV.",
    )
    .refine(
      (pieces) =>
        pieces.every(({ file }) =>
          file.type.startsWith("video/")
            ? file.size <= 500 * 1024 * 1024
            : file.size <= 15 * 1024 * 1024,
        ),
      "Imagens podem ter até 15 MB e vídeos até 500 MB.",
    ),
});

export const postDetailsSchema = postSchema.pick({
  title: true,
  categoryId: true,
  deliveryAt: true,
  description: true,
});

export const commentSchema = z.object({
  author: z.string(),
  text: z
    .string()
    .trim()
    .min(2, "Escreva um comentário antes de enviar.")
    .max(1000, "O comentário pode ter no máximo 1.000 caracteres."),
});

export function firstError(errors: unknown[]) {
  for (const error of errors) {
    if (typeof error === "string") return error;
    if (error && typeof error === "object" && "message" in error)
      return String(error.message);
  }
  return "";
}
