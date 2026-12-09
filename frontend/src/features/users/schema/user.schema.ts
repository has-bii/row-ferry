import { z } from "zod"
import type { User } from "@/types/api"

export const roleOptions = [
	{ value: "admin", label: "Admin" },
	{ value: "member", label: "Member" },
] satisfies { value: User["role"]; label: string }[]

export const roleSchema = z.enum(["admin", "member"] satisfies User["role"][])

export const nameSchema = z.string().trim().min(1, "Name is required.")

const passwordLength = "Password must be 8 to 64 characters."

export const passwordSchema = z
	.string()
	.min(1, "Password is required.")
	.min(8, passwordLength)
	.max(64, passwordLength)

export const confirmPasswordSchema = z.string().min(1, "Confirm the password.")

export const passwordsMatch = (
	data: { password: string; confirmPassword: string },
	ctx: z.RefinementCtx,
) => {
	if (data.password !== data.confirmPassword) {
		ctx.addIssue({ code: "custom", path: ["confirmPassword"], message: "Passwords don't match." })
	}
}
