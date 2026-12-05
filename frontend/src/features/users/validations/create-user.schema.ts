import { z } from "zod"
import { nameSchema, passwordSchema, roleSchema } from "./user.schema"

export const createUserSchema = z.object({
	name: nameSchema,
	email: z.string().min(1, "Email is required.").pipe(z.email("Enter a valid email address.")),
	role: roleSchema,
	password: passwordSchema,
})

export type CreateUserValues = z.infer<typeof createUserSchema>
