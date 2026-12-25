import { z } from "zod";

export const usernameRegex = /^[a-z0-9_-]{3,32}$/;
export const aliasRegex = /^[a-zA-Z0-9_-]{3,32}$/;

export const safeHttpUrl = z
  .string()
  .trim()
  .max(2048, "URL is too long")
  .url("Enter a valid URL (including https://)")
  .refine(
    (val) => {
      try {
        const u = new URL(val);
        return u.protocol === "http:" || u.protocol === "https:";
      } catch {
        return false;
      }
    },
    { message: "URL must start with http:// or https://" },
  );
