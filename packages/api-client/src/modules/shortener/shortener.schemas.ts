import { z } from "zod";
import { aliasRegex, safeHttpUrl } from "../../core/validation";

export const createShortLinkSchema = z.object({
  target_url: safeHttpUrl,
  alias: z
    .string()
    .trim()
    .refine(
      (val) => val === "" || aliasRegex.test(val),
      "Alias must be 3-32 letters, numbers, _ or -",
    ),
});
export type CreateShortLinkFormValues = z.infer<typeof createShortLinkSchema>;

export const updateShortLinkSchema = z.object({
  target_url: safeHttpUrl,
  is_active: z.boolean(),
  expires_at: z.string(),
});
export type UpdateShortLinkFormValues = z.infer<typeof updateShortLinkSchema>;
