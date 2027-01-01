import { z } from "zod";
import { safeHttpUrl, usernameRegex } from "../../core/validation";

export const profilePresetValues = [
  "midnight",
  "minimal",
  "sunset",
  "emerald",
  "neon",
  "paper",
  "bento",
  "aura",
  "noir",
  "matcha",
  "onepiece",
  "doraemon",
  "demonslayer",
  "sakura",
] as const;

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
  preset: z.enum(profilePresetValues),
  background_image: z
    .string()
    .trim()
    .max(2048, "URL is too long")
    .refine(
      (val) => val === "" || safeHttpUrl.safeParse(val).success,
      "Background URL must be a valid http or https URL",
    )
    .optional(),
  hide_branding: z.boolean().optional(),
});
export type ProfileFormValues = z.infer<typeof profileSchema>;
