import { z } from "zod"
import { nameSchema, roleSchema } from "./user.schema"

export const editUserSchema = z.object({
	name: nameSchema,
	role: roleSchema,
})

export type EditUserValues = z.infer<typeof editUserSchema>
