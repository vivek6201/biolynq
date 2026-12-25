import { z } from "zod";
import { usernameRegex } from "../../core/validation";

export const loginSchema = z.object({
  email: z.string().trim().email("Enter a valid email address"),
  password: z.string().min(1, "Password is required"),
});
export type LoginFormValues = z.infer<typeof loginSchema>;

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
});
export type RegisterFormValues = z.infer<typeof registerSchema>;
