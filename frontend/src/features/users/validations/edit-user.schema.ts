import { z } from "zod"

export const editUserSchema = z.object({
	name: z.string().trim().min(1, "Name is required."),
	role: z.enum(["admin", "member"]),
})

export type EditUserValues = z.infer<typeof editUserSchema>
