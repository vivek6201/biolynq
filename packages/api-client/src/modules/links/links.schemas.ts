import { z } from "zod";
import { aliasRegex, safeHttpUrl } from "../../core/validation";

export const createBioLinkSchema = z
  .object({
    title: z
      .string()
      .trim()
      .min(1, "Title is required")
      .max(160, "Max 160 characters"),
    url: safeHttpUrl,
    thumbnail_url: z
      .string()
      .trim()
      .max(2048, "URL is too long")
      .refine(
        (val) => val === "" || safeHttpUrl.safeParse(val).success,
        "Thumbnail URL must be a valid http or https URL",
      ),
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
      });
    }
  });
export type CreateBioLinkFormValues = z.infer<typeof createBioLinkSchema>;

export const updateBioLinkSchema = z
  .object({
    title: z
      .string()
      .trim()
      .min(1, "Title is required")
      .max(160, "Max 160 characters"),
    url: safeHttpUrl,
    thumbnail_url: z
      .string()
      .trim()
      .max(2048, "URL is too long")
      .refine(
        (val) => val === "" || safeHttpUrl.safeParse(val).success,
        "Thumbnail URL must be a valid http or https URL",
      ),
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
      });
    }
  });
export type UpdateBioLinkFormValues = z.infer<typeof updateBioLinkSchema>;
