type FieldErrorValue = string | { message: string } | undefined

export const errorText = (errors: FieldErrorValue[]) =>
	errors.map((error) => (typeof error === "string" ? error : error?.message)).find(Boolean)
