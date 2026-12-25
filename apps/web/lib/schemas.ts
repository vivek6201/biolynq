import { z } from "zod"

const usernameRegex = /^[a-z0-9_-]{3,32}$/
const aliasRegex = /^[a-zA-Z0-9_-]{3,32}$/

const safeHttpUrl = z
  .string()
  .trim()
  .max(2048, "URL is too long")
  .url("Enter a valid URL (including https://)")
  .refine(
    (val) => {
      try {
        const u = new URL(val)
        return u.protocol === "http:" || u.protocol === "https:"
      } catch {
        return false
      }
    },
    { message: "URL must start with http:// or https://" },
  )

export const loginSchema = z.object({
  email: z.string().trim().email("Enter a valid email address"),
  password: z.string().min(1, "Password is required"),
})
export type LoginFormValues = z.infer<typeof loginSchema>

export const registerSchema = z.object({
  display_name: z.string().trim().max(120, "Max 120 characters").optional(),
  username: z
    .string()
    .trim()
    .toLowerCase()
    .regex(usernameRegex, "3-32 lowercase letters, numbers, _ or -"),
  email: z.string().trim().email("Enter a valid email address").max(255),
  password: z
    .string()
    .min(8, "Password must be at least 8 characters")
    .max(128, "Max 128 characters"),
})
export type RegisterFormValues = z.infer<typeof registerSchema>

export const profileSchema = z.object({
  display_name: z
    .string()
    .trim()
    .min(1, "Display name is required")
    .max(120, "Max 120 characters"),
  username: z
    .string()
    .trim()
    .toLowerCase()
    .regex(usernameRegex, "3-32 lowercase letters, numbers, _ or -"),
  bio: z.string().trim().max(500, "Max 500 characters"),
  avatar_url: z
    .string()
    .trim()
    .max(2048, "URL is too long")
    .refine(
      (val) => val === "" || safeHttpUrl.safeParse(val).success,
      "Avatar URL must be a valid http or https URL",
    ),
  is_published: z.boolean(),
  preset: z.enum([
    "midnight",
    "minimal",
    "sunset",
    "emerald",
    "neon",
    "paper",
  ]),
})
export type ProfileFormValues = z.infer<typeof profileSchema>

export const createBioLinkSchema = z
  .object({
    title: z
      .string()
      .trim()
      .min(1, "Title is required")
      .max(160, "Max 160 characters"),
    url: safeHttpUrl,
    shorten: z.boolean(),
    alias: z.string().trim(),
    is_pinned: z.boolean(),
  })
  .superRefine((data, ctx) => {
    if (data.shorten && data.alias !== "" && !aliasRegex.test(data.alias)) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["alias"],
        message: "Alias must be 3-32 letters, numbers, _ or -",
      })
    }
  })
export type CreateBioLinkFormValues = z.infer<typeof createBioLinkSchema>

export const createShortLinkSchema = z.object({
  target_url: safeHttpUrl,
  alias: z
    .string()
    .trim()
    .refine(
      (val) => val === "" || aliasRegex.test(val),
      "Alias must be 3-32 letters, numbers, _ or -",
    ),
})
export type CreateShortLinkFormValues = z.infer<typeof createShortLinkSchema>
