import { z } from "zod"

const lengthMessage = "Password must be 8 to 64 characters."

export const setPasswordSchema = z.object({
	password: z.string().min(8, lengthMessage).max(64, lengthMessage),
})

export type SetPasswordValues = z.infer<typeof setPasswordSchema>
