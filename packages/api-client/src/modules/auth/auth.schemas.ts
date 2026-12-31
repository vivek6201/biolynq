import { z } from "zod"
import { usernameRegex } from "../../core/validation"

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
  accepted_terms: z.boolean().refine((v) => v === true, {
    message: "Please agree to the Terms and Privacy Policy to continue.",
  }),
})
export type RegisterFormValues = z.infer<typeof registerSchema>

export const changePasswordSchema = z
  .object({
    current_password: z.string().min(1, "Current password is required"),
    new_password: z
      .string()
      .min(8, "New password must be at least 8 characters")
      .max(128, "Max 128 characters"),
    confirm_password: z.string().min(1, "Please confirm your new password"),
  })
  .refine((data) => data.new_password === data.confirm_password, {
    path: ["confirm_password"],
    message: "Passwords do not match",
  })
export type ChangePasswordFormValues = z.infer<typeof changePasswordSchema>

export const verifyEmailSchema = z.object({
  code: z
    .string()
    .trim()
    .regex(/^\d{6}$/, "Enter the 6-digit verification code"),
})
export type VerifyEmailFormValues = z.infer<typeof verifyEmailSchema>

export const requestOtpSchema = z.object({
  email: z.string().trim().email("Enter a valid email address").max(255),
})
export type RequestOtpFormValues = z.infer<typeof requestOtpSchema>

export const verifyOtpSchema = z.object({
  code: z
    .string()
    .trim()
    .regex(/^\d{6}$/, "Enter the 6-digit sign-in code"),
})
export type VerifyOtpFormValues = z.infer<typeof verifyOtpSchema>

export const forgotPasswordSchema = z.object({
  email: z.string().trim().email("Enter a valid email address").max(255),
})
export type ForgotPasswordFormValues = z.infer<typeof forgotPasswordSchema>

export const resetPasswordSchema = z
  .object({
    email: z.string().trim().email("Enter a valid email address").max(255),
    code: z
      .string()
      .trim()
      .regex(/^\d{6}$/, "Enter the 6-digit reset code"),
    new_password: z
      .string()
      .min(8, "Password must be at least 8 characters")
      .max(128, "Max 128 characters"),
    confirm_password: z.string().min(1, "Please confirm your new password"),
  })
  .refine((data) => data.new_password === data.confirm_password, {
    path: ["confirm_password"],
    message: "Passwords do not match",
  })
export type ResetPasswordFormValues = z.infer<typeof resetPasswordSchema>
