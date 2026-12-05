import { z } from "zod"
import { passwordSchema } from "./user.schema"

export const setPasswordSchema = z.object({
	password: passwordSchema,
})

export type SetPasswordValues = z.infer<typeof setPasswordSchema>
