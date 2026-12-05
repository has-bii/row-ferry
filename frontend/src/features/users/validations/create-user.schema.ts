import { z } from "zod"

const passwordLength = "Password must be 8 to 64 characters."

export const createUserSchema = z.object({
	name: z.string().trim().min(1, "Name is required."),
	email: z.string().min(1, "Email is required.").pipe(z.email("Enter a valid email address.")),
	role: z.enum(["admin", "member"]),
	password: z
		.string()
		.min(1, "Password is required.")
		.min(8, passwordLength)
		.max(64, passwordLength),
})

export type CreateUserValues = z.infer<typeof createUserSchema>
